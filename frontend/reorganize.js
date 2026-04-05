document.addEventListener('DOMContentLoaded', () => {
    if (!localStorage.getItem('token')) { window.location.href = 'auth.html'; return; }
    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
    });

    initReorganize();

    document.getElementById('propertySelect').addEventListener('change', (e) => {
        const propId = e.target.value;
        if(propId) {
            populateReorganizeTree(propId);
        } else {
            document.getElementById('item-list').innerHTML = '<div class="empty-state">Select a property above to load graph...</div>';
            hideBulkBar();
        }
    });

    // Move Controls
    document.getElementById('initMoveBtn').addEventListener('click', () => showMoveTools());
    document.getElementById('cancelMoveBtn').addEventListener('click', () => hideMoveTools());
    document.getElementById('moveLocation').addEventListener('change', (e) => {
        if(e.target.value) fetchStorageUnitsForMoveDropdown(e.target.value);
    });
    
    document.getElementById('confirmMoveBtn').addEventListener('click', handleBulkMove);
    document.getElementById('bulkSellBtn').addEventListener('click', handleBulkSell);
    document.getElementById('bulkDeleteBtn').addEventListener('click', handleBulkDelete);
});

let globalProfile = null;
let currentPropId = null;
let selectedItems = new Set();
let cachedMoveStorageUnits = [];

async function initReorganize() {
    try {
        globalProfile = await window.apiFetch('/profile');
        const props = await window.apiFetch('/properties');
        const sel = document.getElementById('propertySelect');
        if(props) props.forEach(p => {
            const opt = document.createElement('option');
            opt.value = p.id; opt.textContent = p.name;
            sel.appendChild(opt);
        });

        if (globalProfile && globalProfile.defaultPropertyId) {
            sel.value = globalProfile.defaultPropertyId;
            sel.dispatchEvent(new Event('change'));
        }
    } catch(e) { console.error(e); }
}

async function populateReorganizeTree(propId) {
    currentPropId = propId;
    selectedItems.clear();
    updateBulkBar();

    const treeContainer = document.getElementById('item-list');
    treeContainer.innerHTML = '<div class="text-muted" style="padding:1rem;">Building structural map...</div>';
    
    try {
        const locations = await window.apiFetch(`/locations?propertyId=${propId}`);
        const items = await window.apiFetch(`/items?propertyId=${propId}`);
        
        treeContainer.innerHTML = '';
        if(!locations || locations.length === 0) {
             treeContainer.innerHTML = '<div class="empty-state">This property is natively empty.</div>';
             return;
        }

        // Prepopulate Move Location dropdown
        const moveLocSel = document.getElementById('moveLocation');
        moveLocSel.innerHTML = '<option value="">— Select Room —</option>';
        locations.forEach(l => {
            const opt = document.createElement('option'); opt.value = l.id; opt.textContent = l.name;
            moveLocSel.appendChild(opt);
        });

        for (const loc of locations) {
            const boxes = await window.apiFetch(`/storage?locationId=${loc.id}`);
            
            const roomDiv = document.createElement('div');
            roomDiv.style.marginBottom = '1rem'; roomDiv.style.padding = '0.75rem';
            roomDiv.style.borderRadius = '8px'; roomDiv.style.background = '#f9fafb';
            roomDiv.style.borderLeft = '4px solid #3b82f6';
            
            roomDiv.className = 'drop-zone';
            roomDiv.setAttribute('ondragover', 'handleDragOver(event)');
            roomDiv.setAttribute('ondragleave', 'handleDragLeave(event)');
            roomDiv.setAttribute('ondrop', `handleDrop(event, '${loc.id}')`);
            roomDiv.innerHTML = `<h3 style="margin:0; font-size:1.1rem; color:#1e293b; pointer-events:none;">🚪 ${loc.name} <span class="text-muted" style="font-size:0.75rem; font-weight:normal; margin-left:1rem;">(Drop Zone)</span></h3>
                                 <div id="room_contents_${loc.id}" style="margin-left:1.5rem; margin-top:0.75rem; display:flex; flex-direction:column; gap:0.5rem; pointer-events:none;"></div>`;
            treeContainer.appendChild(roomDiv);

            const contentsDiv = document.getElementById(`room_contents_${loc.id}`);
            
            const roomItems = items.filter(i => i.nestedPath === loc.name);
            roomItems.forEach(i => {
                 contentsDiv.insertAdjacentHTML('beforeend', buildCheckboxRow(i));
            });

            if (boxes) {
                boxes.forEach(box => {
                    const boxDiv = document.createElement('div');
                    boxDiv.style.background = 'white'; boxDiv.style.border = '1px dashed #cbd5e1';
                    boxDiv.className = 'drop-zone';
                    boxDiv.setAttribute('ondragover', 'handleDragOver(event)');
                    boxDiv.setAttribute('ondragleave', 'handleDragLeave(event)');
                    boxDiv.setAttribute('ondrop', `handleDrop(event, '${box.id}')`);
                    
                    let boxHTML = `<div class="flex-between" style="pointer-events:none;">
                        <span style="font-weight:600; color:#334155;">🧰 ${box.name} <span class="text-muted" style="font-size:0.75rem;font-weight:normal;">(${box.type})</span></span>
                        <button onclick="deconstructBox('${box.id}')" class="btn-outline" style="pointer-events:auto; border:none; color:#ef4444; padding:0 0.5rem; cursor:pointer;" title="Destroy Box Structure">Deconstruct</button>
                    </div>`;

                    const boxItems = items.filter(i => i.nestedPath === box.name);
                    if(boxItems.length > 0) {
                        boxHTML += `<div style="margin-top:0.75rem; padding-left:0.75rem; border-left:2px solid #e2e8f0; display:flex; flex-direction:column; gap:0.4rem;">`;
                        boxItems.forEach(i => { boxHTML += buildCheckboxRow(i); });
                        boxHTML += `</div>`;
                    } else {
                        boxHTML += `<div class="text-muted" style="font-size:0.8rem; margin-top:0.3rem;">(Empty)</div>`;
                    }

                    boxDiv.innerHTML = boxHTML;
                    contentsDiv.appendChild(boxDiv);
                });
            }
        }
    } catch(e) { treeContainer.innerHTML = '<div class="error">' + e.message + '</div>'; }
}

function buildCheckboxRow(i) {
    const saleBadge = i.status === 'FOR_SALE' ? '<span class="badge" style="background:#fef3c7; color:#d97706; margin-left:0.5rem; font-size:0.65rem;">🏷️ FOR SALE</span>' : '';
    return `<label draggable="true" ondragstart="handleDragStart(event, '${i.id}')" style="display:flex; align-items:center; gap:0.5rem; background:var(--input-bg); border:1px solid var(--border-color); padding:0.5rem 0.75rem; border-radius:6px; cursor:grab; box-shadow:0 1px 2px rgba(0,0,0,0.05); color:var(--text-main); position:relative; pointer-events:auto;">
        <input type="checkbox" onchange="toggleItem('${i.id}', this.checked)" style="width:1.2rem; height:1.2rem;">
        <div style="flex:1;">📦 <strong>${i.name}</strong> <span class="text-muted" style="font-size:0.8rem">- ${i.notes}</span> ${saleBadge}</div>
    </label>`;
}

window.toggleItem = function(id, isChecked) {
    if(isChecked) selectedItems.add(id);
    else selectedItems.delete(id);
    updateBulkBar();
};

function updateBulkBar() {
    const bar = document.getElementById('bulkActionBar');
    if(selectedItems.size > 0) {
        bar.style.display = 'block';
        document.getElementById('selectedCount').textContent = selectedItems.size;
    } else {
        bar.style.display = 'none';
        hideMoveTools();
    }
}

// --- Drag & Drop Operations ---
window.handleDragStart = function(e, id) {
    let payload = [id];
    // If the physically dragged item is specifically inside the selected box map, bind all selected!
    if(selectedItems.has(id)) {
        payload = Array.from(selectedItems);
    }
    e.dataTransfer.setData('application/json', JSON.stringify({ itemIds: payload }));
    // Provide a neat drag visual natively 
    e.dataTransfer.effectAllowed = 'move';
};

window.handleDragOver = function(e) {
    e.preventDefault(); // Must be called universally enabling Drop
    e.currentTarget.classList.add('drag-over');
    e.dataTransfer.dropEffect = 'move';
};

window.handleDragLeave = function(e) {
    if(e.currentTarget && !e.currentTarget.contains(e.relatedTarget)) {
        e.currentTarget.classList.remove('drag-over');
    }
};

window.handleDrop = async function(e, targetId) {
    e.preventDefault();
    e.stopPropagation(); // Required protecting Bubbling overlaps Drop Events destroying Box limits
    e.currentTarget.classList.remove('drag-over');

    const rawData = e.dataTransfer.getData('application/json');
    if(!rawData) return;
    
    try {
        const parsed = JSON.parse(rawData);
        if(!parsed.itemIds || parsed.itemIds.length === 0) return;
        
        await window.apiFetch('/items/bulk-move', {
             method: 'PUT',
             body: JSON.stringify({ targetId: targetId, itemIds: parsed.itemIds })
        });
        
        selectedItems.clear(); // Drop executed correctly, clear selection checklist gracefully
        populateReorganizeTree(currentPropId);
    } catch(err) { alert('System Move Error: ' + err.message); }
};

window.deconstructBox = async function(id) {
    if(!confirm('Deconstruct this storage unit permanently? (Must be empty)')) return;
    try {
        await window.apiFetch(`/storage?id=${id}`, { method: 'DELETE' });
        populateReorganizeTree(currentPropId);
    } catch(e) { alert(e.message); }
}

function showMoveTools() {
    document.getElementById('primaryTools').style.display = 'none';
    document.getElementById('moveTools').style.display = 'flex';
}
function hideMoveTools() {
    document.getElementById('primaryTools').style.display = 'flex';
    document.getElementById('moveTools').style.display = 'none';
}

async function fetchStorageUnitsForMoveDropdown(locId) {
    const list = document.getElementById('moveStorageList');
    cachedMoveStorageUnits = await window.apiFetch(`/storage?locationId=${locId}`) || [];
    list.innerHTML = '';
    cachedMoveStorageUnits.forEach(u => {
        const opt = document.createElement('option'); opt.value = u.name; list.appendChild(opt);
    });
}

// Bulk API Triggers
async function handleBulkMove() {
    const locId = document.getElementById('moveLocation').value;
    const storageName = document.getElementById('moveStorage').value.trim();
    if(!locId) return alert('Select a target room!');
    
    let targetId = locId;
    if(storageName) {
        const existing = cachedMoveStorageUnits.find(u => u.name.toLowerCase() === storageName.toLowerCase());
        if(existing) targetId = existing.id;
        else {
            const unitType = prompt(`What kind of storage is "${storageName}"? (Box/Shelf)`) || 'Box';
            try {
                const newUnit = await window.apiFetch(`/storage?locationId=${locId}`, {
                    method: 'POST', body: JSON.stringify({ name: storageName, type: unitType })
                });
                targetId = newUnit.id;
            } catch(e) { return alert(e.message); }
        }
    }

    try {
        await window.apiFetch('/items/bulk-move', {
            method: 'PUT',
            body: JSON.stringify({ targetId: targetId, itemIds: Array.from(selectedItems) })
        });
        hideMoveTools();
        populateReorganizeTree(currentPropId);
    } catch(e) { alert(e.message); }
}

async function handleBulkSell() {
    if(!confirm(`Are you absolutely sure you want to logically mark ${selectedItems.size} items for future marketplace sale integrations?`)) return;
    try {
        await window.apiFetch('/items/bulk-sell', {
            method: 'PUT',
            body: JSON.stringify({ itemIds: Array.from(selectedItems) })
        });
        populateReorganizeTree(currentPropId);
    } catch(e) { alert(e.message); }
}

async function handleBulkDelete() {
    if(!confirm(`Are you absolutely sure you want to permanently trash ${selectedItems.size} items?`)) return;
    try {
        await window.apiFetch('/items/bulk-delete', {
            method: 'DELETE',
            body: JSON.stringify({ itemIds: Array.from(selectedItems) })
        });
        populateReorganizeTree(currentPropId);
    } catch(e) { alert(e.message); }
}
