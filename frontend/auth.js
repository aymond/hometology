const API_URL = 'http://localhost:8080/api/v1';

document.addEventListener('DOMContentLoaded', () => {
    // If token exists, redirect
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
        const email = document.getElementById('l_email').value;
        const password = document.getElementById('l_password').value;
        const btn = e.target.querySelector('button');
        btn.disabled = true;
        
        try {
            const res = await fetch(`${API_URL}/auth/login`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password })
            });
            if (!res.ok) throw new Error('Invalid credentials');
            const data = await res.json();
            localStorage.setItem('token', data.token);
            window.location.href = 'profile.html';
        } catch (err) { 
            alert(err.message); 
            btn.disabled = false;
        }
    });

    document.getElementById('registerForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        const fName = document.getElementById('r_firstName').value;
        const lName = document.getElementById('r_lastName').value;
        const email = document.getElementById('r_email').value;
        const password = document.getElementById('r_password').value;
        const btn = e.target.querySelector('button');
        btn.disabled = true;
        
        try {
            const res = await fetch(`${API_URL}/auth/register`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, password, firstName: fName, lastName: lName })
            });
            if (!res.ok) throw new Error('Registration failed, email may already exist');
            alert('Registered successfully! You can now log in.');
            document.getElementById('showLoginBtn').click();
        } catch (err) { 
            alert(err.message);
        } finally {
            btn.disabled = false;
        }
    });
});
