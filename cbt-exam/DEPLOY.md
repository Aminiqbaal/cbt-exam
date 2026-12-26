# Deployment (butuh paket Blaze; pasang Google Cloud CLI)
Sebelum publik: ganti password admin lewat "Reset password", dan matikan pendaftaran mandiri
(Console > Authentication > Settings > User actions > Enable create).

    cd backend && go test ./... && cd ..
    gcloud auth login
    gcloud run deploy cbt-api --source backend --project cbt-exam-cf08c --region asia-southeast2 --allow-unauthenticated
    cd web && npx ng build && cd ..
    npx firebase-tools login
    npx firebase-tools deploy --only hosting,firestore --project cbt-exam-cf08c

Di Cloud Run tidak perlu file service account. Bila muncul error izin saat mengelola pengguna, beri
service account layanan itu peran "Firebase Authentication Admin".
`--allow-unauthenticated` diperlukan; autentikasi dilakukan aplikasi.
Backup: aktifkan jadwal backup Firestore di Google Cloud Console.
Rate limit berlaku per instance dan bukan perlindungan DDoS.
