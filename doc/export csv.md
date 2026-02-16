# Tutorial mendapatkan export dashboard (baca dengan menggunakan nada doraemon)

## 1. Kita jalankan dulu ya adick-adick seperti biasa
ketik `go run .` pada terminal di root

## 2. Buka browser dan masukkan url ini
http://localhost:8080/api/v1/auth/login

## 3. Login dengan email dan password (masukkin ke console aja ini body-nya yh)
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

## 4. nah tinggap copy url ini dan paste ke browser deh (tinggal pilih mau csv atau excel)
nah ini endpointnya :
http://localhost8080/api/v1/admin/dashboard/export?format=csv
http://localhost8080/api/v1/admin/dashboard/export?format=excel

# Detsit
