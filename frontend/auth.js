document.addEventListener('DOMContentLoaded', () => {
    if (localStorage.getItem('token')) {
        window.location.href = 'profile.html';
        return;
    }

    document.getElementById('showRegisterBtn').addEventListener('click', (e) => {
        e.preventDefault();
        document.getElementById('loginSection').style.display = 'none';
        document.getElementById('registerSection').style.display = 'block';
    });

    document.getElementById('showLoginBtn').addEventListener('click', (e) => {
        e.preventDefault();
        document.getElementById('registerSection').style.display = 'none';
        document.getElementById('loginSection').style.display = 'block';
    });

    document.getElementById('loginForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        const btn = e.target.querySelector('button');
        btn.disabled = true;
        
        try {
            const data = await window.apiFetch('/auth/login', {
                method: 'POST',
                body: JSON.stringify({ 
                    email: document.getElementById('l_email').value, 
                    password: document.getElementById('l_password').value 
                })
            });
            localStorage.setItem('token', data.token);
            window.location.href = 'profile.html';
        } catch (err) { 
            alert(err.message); 
            btn.disabled = false;
        }
    });

    document.getElementById('registerForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        const btn = e.target.querySelector('button');
        btn.disabled = true;
        
        try {
            await window.apiFetch('/auth/register', {
                method: 'POST',
                body: JSON.stringify({ 
                    email: document.getElementById('r_email').value, 
                    password: document.getElementById('r_password').value, 
                    firstName: document.getElementById('r_firstName').value, 
                    lastName: document.getElementById('r_lastName').value 
                })
            });
            alert('Registered successfully! You can now log in.');
            document.getElementById('showLoginBtn').click();
        } catch (err) { 
            alert(err.message);
        } finally {
            btn.disabled = false;
        }
    });
});
