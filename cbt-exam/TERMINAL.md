# Update UI/UX (Mac). Dari folder cbt-exam; hentikan backend dan ng serve dulu.
    unzip -o ~/Downloads/cbt-exam-phase16.zip -d ..
    cd backend
    export GOOGLE_APPLICATION_CREDENTIALS="$HOME/Downloads/cbt-exam-cf08c-firebase-adminsdk-fbsvc-ff3d6159f9.json"
    go get firebase.google.com/go/v4 cloud.google.com/go/firestore && go mod tidy
    go test ./... && go run ./cmd/api
Tab kedua, dari folder cbt-exam:
    cp -r frontend/. web/ && cd web && npx ng serve --proxy-config proxy.conf.json

# Prompt untuk asisten coding di terminal
    Baca PROGRESS.md dan CHECKLIST.md. Jalankan aplikasi dan perbaiki error.
    Uji: admin menugaskan guru dan memasukkan siswa ke kelas; login guru dan siswa; cek dashboard,
    menu, jadwal, ubah password, dan penolakan guru pada kelas yang tidak diampu.
    Perbarui PROGRESS.md dan CHECKLIST.md. Jangan commit credential.
