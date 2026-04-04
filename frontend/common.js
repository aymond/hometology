window.API_URL = 'http://localhost:8080/api/v1';

window.apiFetch = async function(endpoint, options = {}) {
    const token = localStorage.getItem('token');
    
    const headers = { ...options.headers };
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    if (options.body && typeof options.body === 'string') {
        headers['Content-Type'] = 'application/json';
    }

    const res = await fetch(`${window.API_URL}${endpoint}`, {
        ...options,
        headers
    });

    if (res.status === 401 && !endpoint.includes('/auth/')) {
        localStorage.removeItem('token');
        window.location.href = 'auth.html';
        throw new Error('Unauthorized');
    }

    if (!res.ok) {
        let errMsg = 'API Error';
        try {
            const errData = await res.json();
            errMsg = errData.error || errMsg;
        } catch(e) {}
        throw new Error(errMsg);
    }

    const targetText = await res.text();
    if (!targetText) return null;
    return JSON.parse(targetText);
};

// --- Theme Controller ---
(function() {
    const stored = localStorage.getItem('theme') || 'light';
    document.documentElement.setAttribute('data-theme', stored);
})();

document.addEventListener('DOMContentLoaded', () => {
    const nav = document.querySelector('nav');
    if (nav) {
        let themeSel = document.createElement('select');
        themeSel.id = 'themeSelector';
        themeSel.style.marginLeft = '1rem';
        themeSel.style.padding = '0.3rem';
        themeSel.style.borderRadius = '4px';
        themeSel.style.border = '1px solid var(--border-color)';
        themeSel.style.background = 'var(--input-bg)';
        themeSel.style.color = 'var(--text-main)';
        themeSel.style.fontSize = '0.8rem';
        
        ['light', 'dark', 'solarized', 'darcula', 'monokai'].forEach(t => {
            const opt = document.createElement('option');
            opt.value = t;
            opt.textContent = t.charAt(0).toUpperCase() + t.slice(1);
            themeSel.appendChild(opt);
        });

        themeSel.value = localStorage.getItem('theme') || 'light';
        
        themeSel.addEventListener('change', (e) => {
            const v = e.target.value;
            localStorage.setItem('theme', v);
            document.documentElement.setAttribute('data-theme', v);
        });

        const tenantInfo = nav.querySelector('.tenant-info');
        if(tenantInfo) tenantInfo.appendChild(themeSel);
    }
});
