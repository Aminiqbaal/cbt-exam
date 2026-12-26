# CBT Exam: Phase 1 (inti)

## Menjalankan
1. Firebase Console: aktifkan Authentication (Email/Password) dan Firestore; unduh service account.
2. Backend:
       cd backend && export GOOGLE_APPLICATION_CREDENTIALS=/path/sa.json
       go get firebase.google.com/go/v4 cloud.google.com/go/firestore && go mod tidy
       SEED_PASSWORD='...' go run ./cmd/seed admin@sekolah.id
       go run ./cmd/api
3. Frontend (dari folder cbt-exam):
       npx @angular/cli@latest new web --style=css --ssr=false
       cp -r frontend/. web/
       cd web && npm i firebase && npx ng add @angular/material
       npx ng serve --proxy-config proxy.conf.json
   Isi apiKey di src/environment.ts lebih dulu.
4. Rules dan deployment: lihat DEPLOY.md.

## Status
Kode tersedia: ADM-001/002/003/004/006/007/008/009, GDS-001..004/006, STM-001..006
(ubah password baru berupa service, belum ada halamannya; riwayat login baru dicatat, belum ditampilkan).
Belum: ADM-005/010, GDS-005, STM-007/008, tiga layout lengkap, Tailwind, rate limiting, OpenAPI,
test frontend dan integrasi Firebase. Phase 1 BELUM dinyatakan lulus.
