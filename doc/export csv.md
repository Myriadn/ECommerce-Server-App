# Yang YTTA - YTTA aja

http://localhost:8080/api/v1/auth/login

fetch('http://localhost:8080/api/v1/auth/login', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json' // Beri tahu server ini adalah raw JSON
  },
  // Ini bagian raw body-nya
  body: JSON.stringify({
    "email": "admin@ecommerce.com",
    "password": "password123"
})
})
.then(response => response.json())
.then(data => console.log('Sukses Login:', data))
.catch(error => console.error('Gagal:', error));

nah ini endpointnya :
http://localhost8080/api/v1/admin/dashboard/export?format=csv
http://localhost8080/api/v1/admin/dashboard/export?format=excel
