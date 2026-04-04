const API_URL = 'http://localhost:8080/api/v1';
const TENANT_ID = 'default';

document.addEventListener('DOMContentLoaded', () => {
    document.getElementById('tenantDisplay').textContent = TENANT_ID;
    fetchMetadata();
    fetchItems();

    document.getElementById('addItemForm').addEventListener('submit', handleFormSubmit);
});

async function fetchMetadata() {
    try {
        const response = await fetch(`${API_URL}/metadata`, {
            headers: { 'X-Tenant-ID': TENANT_ID }
        });
        const data = await response.json();
        
        populateSelect('location', data.locations);
        populateSelect('category', data.categories);
        populateSelect('state', data.states);
    } catch (error) {
        console.error('Error fetching metadata:', error);
    }
}

function populateSelect(elementId, items) {
    const select = document.getElementById(elementId);
    if (!items) return;
    items.forEach(item => {
        const option = document.createElement('option');
        option.value = item.name;
        option.textContent = item.name;
        select.appendChild(option);
    });
}

async function fetchItems() {
    const itemList = document.getElementById('item-list');
    try {
        const response = await fetch(`${API_URL}/items`, {
            headers: { 'X-Tenant-ID': TENANT_ID }
        });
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
        itemList.innerHTML = `<div class="empty-state">No items found. Add one above!</div>`;
        return;
    }

    items.forEach(item => {
        const row = document.createElement('div');
        row.className = 'item-row';
        
        let badgesHTML = '';
        if (item.category) badgesHTML += `<span class="badge cat-badge">${item.category}</span>`;
        if (item.location) badgesHTML += `<span class="badge loc-badge">${item.location}</span>`;
        if (item.state) badgesHTML += `<span class="badge st-badge">${item.state}</span>`;
        if (!badgesHTML) badgesHTML = `<span class="badge empty-badge">Uncategorized</span>`;

        row.innerHTML = `
            <div class="item-info">
                <div class="item-name">${item.name}</div>
                <div class="item-notes">${item.notes || ''}</div>
            </div>
            <div class="item-badges">
                ${badgesHTML}
            </div>
        `;
        itemList.appendChild(row);
    });
}

async function handleFormSubmit(e) {
    e.preventDefault();
    const btn = document.getElementById('submitBtn');
    btn.textContent = 'Adding...';
    btn.disabled = true;

    const reqData = {
        name: document.getElementById('name').value,
        location: document.getElementById('location').value,
        category: document.getElementById('category').value,
        state: document.getElementById('state').value,
        notes: document.getElementById('notes').value
    };

    try {
        const response = await fetch(`${API_URL}/items`, {
            method: 'POST',
            headers: { 
                'X-Tenant-ID': TENANT_ID,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(reqData)
        });

        if (response.ok) {
            document.getElementById('addItemForm').reset();
            await fetchItems();
        } else {
            alert('Failed to add item. Check console.');
            console.error(await response.text());
        }
    } catch (error) {
        console.error('Error submitting form:', error);
    } finally {
        btn.textContent = 'Add Item';
        btn.disabled = false;
    }
}
