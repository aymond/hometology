const API_URL = 'http://localhost:8080/api/v1';

document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = 'auth.html';
        return;
    }

    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
    });

    fetchProfile(token);
    fetchProperties(token);

    document.getElementById('createPropertyForm').addEventListener('submit', (e) => handleCreateProperty(e, token));
});

async function fetchProfile(token) {
    try {
        const res = await fetch(`${API_URL}/profile`, { headers: { 'Authorization': `Bearer ${token}` } });
        if (res.status === 401) {
            localStorage.removeItem('token');
            window.location.href = 'auth.html';
            return;
        }
        const data = await res.json();
        
        document.getElementById('profileDetails').innerHTML = `
            <div><strong>First Name:</strong> ${data.firstName}</div>
            <div><strong>Last Name:</strong> ${data.lastName}</div>
            <div><strong>Email:</strong> ${data.email}</div>
        `;
    } catch (e) { console.error('Failed to load profile', e); }
}

async function fetchProperties(token) {
    try {
        const res = await fetch(`${API_URL}/properties`, { headers: { 'Authorization': `Bearer ${token}` } });
        const list = document.getElementById('propertiesList');
        const properties = await res.json();
        
        list.innerHTML = '';
        if (properties.length === 0) {
            list.innerHTML = '<div class="empty-state">No properties defined. Create one above!</div>';
            return;
        }

        for (const p of properties) {
            const card = document.createElement('div');
            card.className = 'item-row';
            card.style.flexDirection = 'column';
            card.style.alignItems = 'stretch';
            
            card.innerHTML = `
                <div class="flex-between w-full">
                    <div class="item-info">
                        <div class="item-name">${p.name}</div>
                        <div class="item-notes">📍 ${p.address}</div>
                    </div>
                </div>
                <!-- Location specific section inside property -->
                <div style="margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border-color);">
                    <div style="font-weight: 600; font-size: 0.9rem; margin-bottom: 0.5rem;">Rooms / Locations</div>
                    <div id="locs_${p.id}" style="display:flex; gap:0.5rem; flex-wrap:wrap; margin-bottom: 0.5rem;">Loading...</div>
                    <form onsubmit="handleAddLocation(event, '${token}', '${p.id}')" style="display:flex; gap:0.5rem; margin-top:0.5rem;">
                        <input type="text" id="newloc_${p.id}" placeholder="New Room Name" style="padding: 0.4rem; font-size: 0.85rem;" required>
                        <button type="submit" style="padding: 0.4rem 1rem; font-size: 0.85rem;">Add Room</button>
                    </form>
                </div>
            `;
            list.appendChild(card);
            
            // load locs for this property
            fetchLocations(token, p.id);
        }
    } catch (e) { console.error('Failed to load properties', e); }
}

async function fetchLocations(token, propId) {
    try {
        const res = await fetch(`${API_URL}/locations?propertyId=${propId}`, { headers: { 'Authorization': `Bearer ${token}` } });
        const locs = await res.json();
        const container = document.getElementById(`locs_${propId}`);
        container.innerHTML = '';
        
        if (locs.length === 0) {
            container.innerHTML = '<span class="text-muted" style="font-size:0.8rem;">No rooms defined yet.</span>';
            return;
        }
        
        locs.forEach(l => {
            container.innerHTML += `<span class="badge loc-badge">${l.name}</span>`;
        });
    } catch (e) { console.error('Failed locs', e); }
}

async function handleCreateProperty(e, token) {
    e.preventDefault();
    const btn = e.target.querySelector('button');
    btn.textContent = 'Saving...';
    try {
        const name = document.getElementById('p_name').value;
        const address = document.getElementById('p_address').value;
        
        const res = await fetch(`${API_URL}/properties`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, address })
        });
        
        if (res.ok) {
            document.getElementById('createPropertyForm').reset();
            fetchProperties(token);
        }
    } catch (e) {
        console.error(e);
    } finally {
        btn.textContent = 'Create Property';
    }
}

// Global scope so inline form onsubmit can call it
window.handleAddLocation = async function(e, token, propId) {
    e.preventDefault();
    const input = document.getElementById(`newloc_${propId}`);
    const name = input.value;
    try {
        const res = await fetch(`${API_URL}/locations?propertyId=${propId}`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' },
            body: JSON.stringify({ name })
        });
        if (res.ok) {
            input.value = '';
            fetchLocations(token, propId);
        }
    } catch (err) { console.error(err); }
};
