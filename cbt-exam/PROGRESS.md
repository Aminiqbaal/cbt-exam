# Progress (26 Des 2026)
| Phase | Status | Catatan |
|---|---|---|
| 1 Auth, RBAC, DB | Sebagian | Tes RBAC lulus; build Angular berhasil; belum diuji dengan Firebase |
| 2 User, akademik, kelas, mapel | Sebagian | Tambah, daftar, aktif/nonaktif (Admin); tes handler dan build lulus |
| 3 Bank soal, audio, ujian, jadwal | Sebagian | Diuji pengguna; audio belum |
| 4 Mesin ujian, listening, keamanan | Sebagian | Diuji pengguna; listening belum |
| 5 Monitoring, penilaian, hasil | Sebagian | Diuji pengguna |
| 6 Laporan, notifikasi, audit | Sebagian | Laporan ujian, CSV, cetak, pengumuman, nama lembaga, audit log; belum diuji dengan Firebase |
| 7 Testing dan deployment | Sebagian | Tes keamanan sesi, rate limit, berkas deploy; belum ada tes integrasi, beban, atau deploy |

Sisa Phase 1: manajemen sesi, 3 layout, Tailwind, rate limiting, OpenAPI, halaman ubah password.
Sisa Phase 2: edit/hapus, pencarian dan filter, import/export Excel, reset password oleh admin, ubah role,
penempatan peserta dan pengampu, relasi antar-data, semester/kelas berinduk, jenjang, halaman Guru dan Siswa.
Belum dikompilasi: backend/cmd (butuh dependensi Firebase).

Sisa Phase 3: audio (upload dan streaming), tipe soal lain, edit/hapus, import, preview, token, randomisasi,
passing grade, terbitkan ujian, kalender, pembatasan guru ke mapel yang diampu. Daftar dibatasi 100 data.

Sisa Phase 4: listening dan audio satu kali putar, navigasi per soal, tandai soal, acak soal, batas pelanggaran
dan terminasi, Safe Exam Browser. Auto-submit server hanya terjadi saat ada permintaan; bila siswa menutup
browser, sesi belum dinilai sampai dibuka lagi (perlu job terjadwal).

Sisa Phase 5: monitoring real-time (kini polling 10 detik), status koneksi dan audio, koreksi esai, komentar,
KKM/kelulusan, pembahasan, riwayat nilai. Sesi kedaluwarsa difinalisasi saat halaman pantau dibuka.

Sisa Phase 6: Excel asli (kini CSV), laporan kelas dan mapel, grafik, notifikasi push dan otomatis, logo, tema,
backup, retensi, audit untuk soal dan ujian.

Sisa Phase 7: tes integrasi Firebase, tes unit frontend, tes konkurensi dan performa, uji keamanan menyeluruh,
deploy percobaan, monitoring aplikasi. Kueri monitoring dan laporan membaca per peserta (biaya perlu diukur).

## Perbaikan Guru dan Mahasiswa
Menu samping, dashboard, jadwal, ubah password, penugasan guru, dan pembatasan akses guru. Belum diuji dengan Firebase.
Soal dan ujian guru yang baru wajib sesuai penugasan. Belum: edit/hapus, detail peserta, nomor induk, foto,
prodi/semester, kalender, riwayat login, listening.

## Perbaikan UI/UX
Gaya seragam, halaman Penugasan (pilih dari daftar), panduan di dashboard admin. Belum diuji di browser.

## Penugasan dan tampilan
Riwayat penugasan, anggota kelas, dosen dapat memasukkan siswa ke kelas yang diampu, tema tampilan baru. Belum diuji di browser dan Firebase.

## Editor dan audio
TinyMCE (lisensi GPL, dimuat dari CDN), upload audio MP3/WAV/OGG/M4A/WEBM, audio siswa satu kali putar. Disimpan di backend/audio-data,
atau Firebase Storage bila STORAGE_BUCKET diisi (wajib untuk Cloud Run). Belum diuji di browser dan Firebase.
Belum: rekam suara langsung, izin putar ulang oleh pengawas, status COMPLETED/INTERRUPTED, satu audio untuk banyak soal.

## Mode ujian terkunci
Layar penuh wajib, soal ditutup saat keluar, blokir terjemahan otomatis, salin, klik kanan, dan pintasan umum. Belum diuji di browser.
Tidak bisa mencegah: perangkat kedua, ekstensi, aplikasi lain di luar browser. Belum: batas pelanggaran otomatis, Safe Exam Browser.

## Perbaikan ujian
Pesan error jelas, pilih banyak soal, token ditentukan dosen, simpan sekaligus terbitkan. Belum diuji di browser dan Firebase.

## Penilaian dan tampilan CBT
Pengurangan nilai jawaban salah, bank soal dengan kunci, rincian benar/salah per peserta, tombol aksi terpisah,
halaman ujian per nomor dengan navigasi dan ragu-ragu. Belum diuji di browser dan Firebase.
Nilai ujian yang sudah dikumpulkan tidak dihitung ulang. Belum: edit dan hapus soal.

## Sapaan dan UI/UX
Sapaan sesuai jam, bilah atas dengan avatar, menu cepat, serta tampilan baru Profil, Kelola data, Pengumuman,
Laporan, Monitoring. Belum diperiksa di browser.

## Profil dan navigasi
Tombol kembali, menu avatar, unggah foto (diperkecil, disimpan di dokumen users), NIDN/NIP dan NIM.
Belum diuji di browser dan Firebase. Pengguna masih bisa mengubah nomor induknya sendiri.
