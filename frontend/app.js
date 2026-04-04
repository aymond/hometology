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

    fetchItems(token);
    fetchPropertiesForDropdown(token);

    document.getElementById('propertySelect').addEventListener('change', (e) => {
        const propId = e.target.value;
        if(propId) fetchLocationsForDropdown(token, propId);
        else document.getElementById('locationSelect').disabled = true;
    });

    document.getElementById('addItemForm').addEventListener('submit', (e) => handleFormSubmit(e, token));
});

async function fetchPropertiesForDropdown(token) {
    const res = await fetch(`${API_URL}/properties`, { headers: { 'Authorization': `Bearer ${token}` }});
    const props = await res.json();
    const sel = document.getElementById('propertySelect');
    props.forEach(p => {
        const opt = document.createElement('option');
        opt.value = p.id; opt.textContent = p.name;
        sel.appendChild(opt);
    });
}

async function fetchLocationsForDropdown(token, propId) {
    const res = await fetch(`${API_URL}/locations?propertyId=${propId}`, { headers: { 'Authorization': `Bearer ${token}` }});
    const locs = await res.json();
    const sel = document.getElementById('locationSelect');
    sel.innerHTML = '<option value="">— Select Room —</option>';
    sel.disabled = false;
    locs.forEach(l => {
        const opt = document.createElement('option');
        opt.value = l.id; opt.textContent = l.name;
        sel.appendChild(opt);
    });
}

async function fetchItems(token) {
    const itemList = document.getElementById('item-list');
    try {
        const response = await fetch(`${API_URL}/items`, {
            headers: { 'Authorization': `Bearer ${token}` }
        });
        if(response.status === 401) { window.location.href = 'auth.html'; return; }
        const items = await response.json();
        renderItems(items);
    } catch (error) {
        console.error('Error fetching items:', error);
        itemList.innerHTML = `<div class="empty-state error">Failed to load items. Is the backend running?</div>`;
    }
}

function renderItems(items) {
    const itemList = document.getElementById('item-list');
    itemList.innerHTML = '';
    
    if (!items || items.length === 0) {
        itemList.innerHTML = `<div class="empty-state">No items found across your properties. Add one above!</div>`;
        return;
    }

    items.forEach(item => {
        const row = document.createElement('div');
        row.className = 'item-row';
        row.innerHTML = `
            <div class="item-info">
                <div class="item-name">${item.name}</div>
                <div class="item-notes">${item.notes || ''}</div>
            </div>
            <div class="item-badges">
                <span class="badge" style="background:#e0e7ff; color:#4338ca;">Stored</span>
            </div>
        `;
        itemList.appendChild(row);
    });
}

async function handleFormSubmit(e, token) {
    e.preventDefault();
    const btn = document.getElementById('submitBtn');
    btn.textContent = 'Adding...';
    btn.disabled = true;

    const locId = document.getElementById('locationSelect').value;
    if(!locId) {
        alert("Select a room first!");
        btn.textContent = 'Store Item';
        btn.disabled = false;
        return;
    }

    const reqData = {
        name: document.getElementById('name').value,
        notes: document.getElementById('notes').value,
        locationId: locId
    };

    try {
        const response = await fetch(`${API_URL}/items`, {
            method: 'POST',
            headers: { 
                'Authorization': `Bearer ${token}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(reqData)
        });

        if (response.ok) {
            document.getElementById('name').value = '';
            document.getElementById('notes').value = '';
            await fetchItems(token);
        } else {
            alert('Failed to add item. Ensure property ownership.');
        }
    } catch (error) {
        console.error('Error:', error);
    } finally {
        btn.textContent = 'Store Item';
        btn.disabled = false;
    }
}
