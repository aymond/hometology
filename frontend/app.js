document.addEventListener('DOMContentLoaded', () => {
    if (!localStorage.getItem('token')) { window.location.href = 'auth.html'; return; }

    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
    });

    initDashboard();

    document.getElementById('propertySelect').addEventListener('change', (e) => {
        const propId = e.target.value;
        const locSel = document.getElementById('locationSelect');
        const storeInp = document.getElementById('storageInput');
        if(propId) {
            fetchLocationsForDropdown(propId);
            populatePropertyTree(propId);
        } else {
            locSel.disabled = true;
            locSel.innerHTML = '<option value="">— Select Room —</option>';
            storeInp.disabled = true;
            storeInp.value = '';
            document.getElementById('item-list').innerHTML = '<div class="empty-state">Select a property above to load graph...</div>';
        }
    });

    document.getElementById('locationSelect').addEventListener('change', (e) => {
        const locId = e.target.value;
        if(locId) fetchStorageUnitsForDropdown(locId);
        else {
            const storeInp = document.getElementById('storageInput');
            if(storeInp) {
                 storeInp.disabled = true;
                 storeInp.value = '';
            }
        }
    });

    document.getElementById('addItemForm').addEventListener('submit', handleFormSubmit);
});

let globalProfile = null;
let cachedStorageUnits = [];

async function initDashboard() {
    try {
        globalProfile = await window.apiFetch('/profile');
        await fetchPropertiesForDropdown();
    } catch(e) { console.error(e); }
}

async function fetchPropertiesForDropdown() {
    try {
        const props = await window.apiFetch('/properties');
        const sel = document.getElementById('propertySelect');
        sel.innerHTML = '<option value="">— Select Property —</option>';
        if(props) props.forEach(p => {
            const opt = document.createElement('option');
            opt.value = p.id; opt.textContent = p.name;
            sel.appendChild(opt);
        });

        if (globalProfile && globalProfile.defaultPropertyId) {
            const defaultOpt = Array.from(sel.options).find(o => o.value === globalProfile.defaultPropertyId);
            if(defaultOpt) {
                sel.value = defaultOpt.value;
                sel.dispatchEvent(new Event('change'));
            }
        }
    } catch(e) {}
}

async function fetchLocationsForDropdown(propId) {
    try {
        const locs = await window.apiFetch(`/locations?propertyId=${propId}`);
        const sel = document.getElementById('locationSelect');
        sel.innerHTML = '<option value="">— Select Room —</option>';
        sel.disabled = false;
        if(locs) locs.forEach(l => {
            const opt = document.createElement('option');
            opt.value = l.id; opt.textContent = l.name;
            sel.appendChild(opt);
        });
    } catch(e) {}
}

async function fetchStorageUnitsForDropdown(locId) {
    try {
        const inp = document.getElementById('storageInput');
        const datalist = document.getElementById('storageList');
        const units = await window.apiFetch(`/storage?locationId=${locId}`);
        
        cachedStorageUnits = units || [];
        datalist.innerHTML = '';
        inp.disabled = false;
        
        cachedStorageUnits.forEach(u => {
            const opt = document.createElement('option');
            opt.value = u.name;
            datalist.appendChild(opt);
        });
    } catch(e) {}
}

async function populatePropertyTree(propId) {
    const treeContainer = document.getElementById('item-list');
    treeContainer.innerHTML = '<div class="text-muted" style="padding:1rem;">Building hierarchy dependencies...</div>';
    
    try {
        const locations = await window.apiFetch(`/locations?propertyId=${propId}`);
        // Utilizing the newly exposed filtered HTTP endpoint bypassing flat Cartesian models!
        const items = await window.apiFetch(`/items?propertyId=${propId}`);
        
        treeContainer.innerHTML = '';
        if(!locations || locations.length === 0) {
             treeContainer.innerHTML = '<div class="empty-state">This property is empty. Create a room to begin!</div>';
             return;
        }

        for (const loc of locations) {
            // N+1 ok here for UI assembly given constrained scope contexts via Neo4j performance graph mappings
            const boxes = await window.apiFetch(`/storage?locationId=${loc.id}`);
            
            const roomDiv = document.createElement('div');
            roomDiv.style.marginBottom = '1rem';
            roomDiv.style.padding = '0.75rem';
            roomDiv.style.borderRadius = '8px';
            roomDiv.style.background = '#f9fafb';
            roomDiv.style.borderLeft = '4px solid #3b82f6';
            
            roomDiv.innerHTML = `<h3 style="margin:0; font-size:1.1rem; color:#1e293b;">🚪 ${loc.name}</h3>
                                 <div id="room_contents_${loc.id}" style="margin-left:1.5rem; margin-top:0.75rem; display:flex; flex-direction:column; gap:0.5rem;"></div>`;
            treeContainer.appendChild(roomDiv);

            const contentsDiv = document.getElementById(`room_contents_${loc.id}`);
            
            // Map items loosely scattered securely into the Room base directly explicitly resolving relationships
            const roomItems = items.filter(i => i.nestedPath === loc.name);
            roomItems.forEach(i => {
                 const saleBadge = i.status === 'FOR_SALE' ? '<span class="badge" style="background:#fef3c7; color:#d97706; margin-left:0.5rem; font-size:0.65rem;">🏷️ FOR SALE</span>' : '';
                 contentsDiv.insertAdjacentHTML('beforeend', `<div style="background:var(--row-bg); border:1px solid var(--border-color); padding:0.5rem 0.75rem; border-radius:6px; box-shadow:0 1px 2px rgba(0,0,0,0.05); color:var(--text-main);">📦 <strong>${i.name}</strong> <span class="text-muted" style="font-size:0.8rem">- ${i.notes}</span> ${saleBadge}</div>`);
            });

            if (boxes) {
                boxes.forEach(box => {
                    const boxDiv = document.createElement('div');
                    boxDiv.style.background = 'white';
                    boxDiv.style.border = '1px dashed #cbd5e1';
                    boxDiv.style.padding = '0.75rem';
                    boxDiv.style.borderRadius = '6px';
                    
                    let boxHTML = `<div class="flex-between">
                        <span style="font-weight:600; color:#334155;">🧰 ${box.name} <span class="text-muted" style="font-size:0.75rem;font-weight:normal;">(${box.type})</span></span>
                    </div>`;

                    const boxItems = items.filter(i => i.nestedPath === box.name);
                    if(boxItems.length > 0) {
                        boxHTML += `<div style="margin-top:0.75rem; padding-left:0.75rem; border-left:2px solid var(--border-color); display:flex; flex-direction:column; gap:0.4rem;">`;
                        boxItems.forEach(i => {
                            const saleBadge = i.status === 'FOR_SALE' ? '<span class="badge" style="background:#fef3c7; color:#d97706; margin-left:0.5rem; font-size:0.65rem;">🏷️ FOR SALE</span>' : '';
                            boxHTML += `<div style="font-size:0.95rem; color:var(--text-main);">↳ ${i.name} <span class="text-muted" style="font-size:0.75rem;">${i.notes}</span> ${saleBadge}</div>`;
                        });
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

async function handleFormSubmit(e) {
    e.preventDefault();
    const btn = document.getElementById('submitBtn');
    btn.textContent = 'Adding...'; btn.disabled = true;

    const propId = document.getElementById('propertySelect').value;
    const locId = document.getElementById('locationSelect').value;
    const storageName = document.getElementById('storageInput').value.trim();
    let storageId = null;

    if(!locId) {
        alert("Select a room first!");
        btn.textContent = 'Store Item'; btn.disabled = false;
        return;
    }

    if (storageName) {
        const existing = cachedStorageUnits.find(u => u.name.toLowerCase() === storageName.toLowerCase());
        if (existing) {
            storageId = existing.id;
        } else {
            const unitType = prompt(`What kind of storage is "${storageName}"? (e.g. Box, Shelf, Tote)`) || 'Box';
            try {
                const newUnit = await window.apiFetch(`/storage?locationId=${locId}`, {
                    method: 'POST',
                    body: JSON.stringify({ name: storageName, type: unitType })
                });
                storageId = newUnit.id;
                cachedStorageUnits.push(newUnit); 
            } catch(err) {
                alert("Failed to create storage box: " + err.message);
                btn.textContent = 'Store Item'; btn.disabled = false;
                return;
            }
        }
    }

    try {
        await window.apiFetch('/items', {
            method: 'POST',
            body: JSON.stringify({
                name: document.getElementById('name').value,
                notes: document.getElementById('notes').value,
                targetId: storageId || locId 
            })
        });
        
        document.getElementById('name').value = '';
        document.getElementById('notes').value = '';
        document.getElementById('storageInput').value = '';
        
        // Refresh spatial graph
        populatePropertyTree(propId);
    } catch (e) { alert(e.message); } finally { btn.textContent = 'Store Item'; btn.disabled = false; }
}
