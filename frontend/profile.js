document.addEventListener('DOMContentLoaded', () => {
    if (!localStorage.getItem('token')) { window.location.href = 'auth.html'; return; }

    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
    });

    fetchProfile();
    fetchProperties();
    fetchGlobalItems();

    document.getElementById('createPropertyForm').addEventListener('submit', handleCreateProperty);
});

let cachedProfile = null;

async function fetchProfile() {
    try {
        cachedProfile = await window.apiFetch('/profile');
        document.getElementById('profileDetails').innerHTML = `
            <div><strong>First Name:</strong> ${cachedProfile.firstName}</div>
            <div><strong>Last Name:</strong> ${cachedProfile.lastName}</div>
            <div><strong>Email:</strong> ${cachedProfile.email}</div>
        `;
    } catch (e) { console.error(e); }
}

async function fetchGlobalItems() {
    const itemList = document.getElementById('item-list');
    try {
        const items = await window.apiFetch('/items');
        itemList.innerHTML = '';
        if (!items || items.length === 0) {
            itemList.innerHTML = `<div class="empty-state">No items found globally. Add one via the app interface!</div>`;
            return;
        }
        items.forEach(item => {
            const saleBadge = item.status === 'FOR_SALE' ? '<span class="badge" style="background:#fef3c7; color:#d97706; margin-left:0.5rem; font-size:0.65rem;">🏷️ FOR SALE</span>' : '';
            const row = document.createElement('div');
            row.className = 'item-row';
            row.innerHTML = `
                <div class="item-info">
                    <div class="item-name">${item.name} ${saleBadge}</div>
                    <div class="item-notes">${item.notes || ''}</div>
                </div>
                <div class="item-badges">
                    <span class="badge" style="background:#e0e7ff; color:#4338ca;">📍 ${item.nestedPath || 'Stored'}</span>
                </div>
            `;
            itemList.appendChild(row);
        });
    } catch (e) {
        itemList.innerHTML = `<div class="empty-state error">${e.message}</div>`;
    }
}

async function fetchProperties() {
    try {
        const list = document.getElementById('propertiesList');
        const properties = await window.apiFetch('/properties');
        
        list.innerHTML = '';
        if (!properties || properties.length === 0) {
            list.innerHTML = '<div class="empty-state">No properties defined. Create one above!</div>';
            return;
        }

        for (const p of properties) {
            const isDefault = (cachedProfile && p.id === cachedProfile.defaultPropertyId);
            const card = document.createElement('div');
            card.className = 'item-row';
            card.style.flexDirection = 'column';
            card.style.alignItems = 'stretch';
            
            card.innerHTML = `
                <div class="flex-between w-full">
                    <div class="item-info">
                        <div class="item-name">${p.name} ${isDefault ? '<span class="badge" style="background:#dcfce7;color:#166534;margin-left:0.5rem;">Default</span>' : ''}</div>
                        <div class="item-notes">📍 ${p.address}</div>
                    </div>
                    ${!isDefault ? `<button onclick="setDefaultProperty('${p.id}')" style="font-size:0.75rem; padding:0.3rem 0.6rem; margin-top:0.3rem;" class="btn-outline">Set Default</button>` : ''}
                </div>
                <div style="margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);">
                    <div style="font-weight: 600; font-size: 0.9rem; margin-bottom: 0.5rem;">Rooms / Locations</div>
                    <div id="locs_${p.id}" style="display:flex; gap:0.5rem; flex-wrap:wrap; margin-bottom: 0.5rem;">Loading...</div>
                    <form onsubmit="handleAddLocation(event, '${p.id}')" style="display:flex; gap:0.5rem; margin-top:0.5rem;">
                        <input type="text" id="newloc_${p.id}" placeholder="New Room Name" style="padding: 0.4rem; font-size: 0.85rem;" required>
                        <button type="submit" style="padding: 0.4rem 1rem; font-size: 0.85rem;">Add Room</button>
                    </form>
                </div>
            `;
            list.appendChild(card);
            fetchLocations(p.id);
        }
    } catch (e) { console.error(e); }
}

window.setDefaultProperty = async function(propId) {
    try {
        await window.apiFetch('/profile/default-property', {
            method: 'PUT',
            body: JSON.stringify({ propertyId: propId })
        });
        await fetchProfile(); // Recache profile data
        fetchProperties(); // Re-render lists
    } catch(err) { alert(err.message); }
};

async function fetchLocations(propId) {
    try {
        const locs = await window.apiFetch(`/locations?propertyId=${propId}`);
        const container = document.getElementById(`locs_${propId}`);
        container.innerHTML = '';
        
        if (!locs || locs.length === 0) {
            container.innerHTML = '<span class="text-muted" style="font-size:0.8rem;">No rooms defined yet.</span>';
            return;
        }
        
        for (const l of locs) {
            const span = document.createElement('span');
            span.className = 'badge loc-badge';
            span.textContent = l.name;
            container.appendChild(span);
        }
    } catch (e) { console.error(e); }
}

async function handleCreateProperty(e) {
    e.preventDefault();
    const btn = e.target.querySelector('button');
    btn.textContent = 'Saving...';
    try {
        await window.apiFetch('/properties', {
            method: 'POST',
            body: JSON.stringify({ 
                name: document.getElementById('p_name').value, 
                address: document.getElementById('p_address').value 
            })
        });
        document.getElementById('createPropertyForm').reset();
        fetchProperties();
    } catch (e) { alert(e.message); } finally { btn.textContent = 'Create Property'; }
}

window.handleAddLocation = async function(e, propId) {
    e.preventDefault();
    const input = document.getElementById(`newloc_${propId}`);
    try {
        await window.apiFetch(`/locations?propertyId=${propId}`, {
            method: 'POST',
            body: JSON.stringify({ name: input.value })
        });
        input.value = '';
        fetchLocations(propId);
    } catch (err) { alert(err.message); }
};
