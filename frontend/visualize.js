document.addEventListener('DOMContentLoaded', () => {
    if (!localStorage.getItem('token')) { window.location.href = 'auth.html'; return; }
    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
    });

    initVisualizer();

    document.getElementById('renderBtn').addEventListener('click', handleRender);
});

let globalProps = [];
let enginesLoaded = { vis: false, mermaid: false };

async function initVisualizer() {
    try {
        const profile = await window.apiFetch('/profile');
        globalProps = await window.apiFetch('/properties');
        
        const sel = document.getElementById('propertySelect');
        if(globalProps) globalProps.forEach(p => {
            const opt = document.createElement('option');
            opt.value = p.id; opt.textContent = p.name;
            sel.appendChild(opt);
        });

        if (profile && profile.defaultPropertyId) {
            sel.value = profile.defaultPropertyId;
        }
    } catch(e) { console.error(e); }
}

function loadScript(url) {
    return new Promise((resolve, reject) => {
        const s = document.createElement('script');
        s.src = url;
        s.onload = resolve;
        s.onerror = reject;
        document.head.appendChild(s);
    });
}

async function fetchHierarchicalData(propId) {
    const data = { nodes: [], edges: [] };
    const prop = globalProps.find(p => p.id === propId);
    if(!prop) return data;

    // Mapping Root Node
    data.nodes.push({ id: prop.id, label: prop.name, font: {bold: true, color: 'white'}, shape: 'box', color: '#1d4ed8' });

    let locs = await window.apiFetch(`/locations?propertyId=${propId}`);
    let items = await window.apiFetch(`/items?propertyId=${propId}`);
    if(!locs) locs = [];
    if(!items) items = [];

    for (const l of locs) {
        data.nodes.push({ id: l.id, label: `🚪 ${l.name}`, shape: 'box', color: '#93c5fd' });
        data.edges.push({ from: prop.id, to: l.id });

        const boxes = await window.apiFetch(`/storage?locationId=${l.id}`) || [];
        
        // Find items natively inside the room directly
        items.filter(i => i.nestedPath === l.name).forEach(i => {
           data.nodes.push({ id: i.id, label: `📦 ${i.name}`, shape: 'ellipse', color: '#f8fafc', font: {size: 11} });
           data.edges.push({ from: l.id, to: i.id });
        });

        // Loop storage boxes
        boxes.forEach(b => {
           data.nodes.push({ id: b.id, label: `🧰 ${b.name}`, shape: 'box', color: '#cbd5e1' });
           data.edges.push({ from: l.id, to: b.id });

           // Assign Items dynamically nested in boxes
           items.filter(i => i.nestedPath === b.name).forEach(i => {
               data.nodes.push({ id: i.id, label: `📦 ${i.name}`, shape: 'ellipse', color: '#f8fafc', font: {size: 11} });
               data.edges.push({ from: b.id, to: i.id });
           });
        });
    }
    return data;
}

async function handleRender() {
    const propId = document.getElementById('propertySelect').value;
    const engineMode = document.getElementById('engineSelect').value;
    const container = document.getElementById('graph-container');

    if(!propId) return alert('Select target property.');
    
    document.getElementById('renderBtn').textContent = 'Generating Maps...';
    container.innerHTML = '<div class="empty-state" style="margin-top:200px;">Calculating topological abstractions iteratively...</div>';

    try {
        const dataset = await fetchHierarchicalData(propId);
        
        // Mode 1: MERMAID 
        if (engineMode === 'mermaid') {
            if(!enginesLoaded.mermaid) {
                await loadScript('https://cdn.jsdelivr.net/npm/mermaid@10.6.1/dist/mermaid.min.js');
                mermaid.initialize({ startOnLoad: false, theme: 'default' });
                enginesLoaded.mermaid = true;
            }
            renderMermaid(dataset, container);

        // Mode 2: VIS.JS
        } else {
            if(!enginesLoaded.vis) {
                await loadScript('https://unpkg.com/vis-network/standalone/umd/vis-network.min.js');
                enginesLoaded.vis = true;
            }
            renderVis(dataset, container, engineMode);
        }
    } catch(e) {
        container.innerHTML = `<div class="error" style="margin-top:200px;">${e.message}</div>`;
    } finally {
        document.getElementById('renderBtn').textContent = 'Render Topology Engine';
    }
}

function renderMermaid(dataset, container) {
    let mCode = "graph TD\n";
    // Sanitize node labels to avoid mermaid breaking string parses natively
    dataset.nodes.forEach(n => {
        let text = n.label.replace(/"/g, '').replace(/\(/g, '[').replace(/\)/g, ']');
        mCode += `  ${n.id}["${text}"]\n`;
    });
    dataset.edges.forEach(e => {
        mCode += `  ${e.from} --> ${e.to}\n`;
    });

    container.innerHTML = `<div class="mermaid">${mCode}</div>`;
    // Asynchronously render SVG logic inside container seamlessly
    mermaid.run({ querySelector: '.mermaid' });
}

function renderVis(dataset, container, engineMode) {
    container.innerHTML = ''; // wipe loader
    const data = {
        nodes: new vis.DataSet(dataset.nodes),
        edges: new vis.DataSet(dataset.edges)
    };

    let options = {
        edges: {
            arrows: 'to',
            smooth: { type: 'cubicBezier', forceDirection: 'vertical', roundness: 0.4 }
        },
        physics: false
    };

    if (engineMode === 'vis_hierarchical') {
        options.layout = {
            hierarchical: {
                direction: 'UD',
                sortMethod: 'directed',
                nodeSpacing: 150,
                levelSeparation: 120
            }
        };
    } else if (engineMode === 'vis_physics') {
        options.layout = { hierarchical: false };
        options.physics = {
            enabled: true,
            barnesHut: { gravitationalConstant: -2000, centralGravity: 0.3, springLength: 95 },
            solver: 'barnesHut'
        };
    }

    new vis.Network(container, data, options);
}
