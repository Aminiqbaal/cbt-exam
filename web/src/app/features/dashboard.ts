import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe, KeyValuePipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { RouterLink } from '@angular/router';
import { greeting } from '../core/greeting';

export interface Data {
  profile: { name?: string; email: string; role: 'ADM' | 'GDS' | 'STM' };
  stats: Record<string, number>;
  teaching: { class: string; subject: string; teacher: string }[];
  exams: { id: string; title: string; duration: number; startAt: string; endAt: string; status: string }[];
}

const ACTIONS = {
  ADM: [['data', '🗂️', 'Kelola data', 'Pengguna, kelas, mata pelajaran'], ['assign', '🧑‍🏫', 'Penugasan', 'Atur guru dan siswa'], ['exams', '📝', 'Soal dan ujian', 'Susun dan terbitkan']],
  GDS: [['exams', '📝', 'Buat soal dan ujian', 'Bank soal, jadwal, token'], ['assign', '🧑‍🎓', 'Kelas dan siswa', 'Lihat dan tambah anggota'], ['info', '📣', 'Pengumuman', 'Sampaikan informasi']],
  STM: [['exams', '✏️', 'Kerjakan ujian', 'Siapkan token dari dosen'], ['info', '📣', 'Pengumuman', 'Informasi terbaru'], ['profile', '👤', 'Profil', 'Akun dan password']],
};
const BASE = { ADM: '/admin', GDS: '/teacher', STM: '/student' };

@Component({
  selector: 'app-dashboard',
  imports: [DatePipe, KeyValuePipe, RouterLink],
  template: `
    <p role="status">{{ error() }}</p>
    @if (data(); as d) {
      <header class="hero"><h1>{{ hello }}, {{ d.profile.name || d.profile.email }} 👋</h1>{{ today | date: 'dd/MM/yyyy' }} · Semoga lancar hari ini.</header>
      @if (d.profile.role === 'STM' && d.stats['AKTIF']) {
        <p role="status">🔔 Ada {{ d.stats['AKTIF'] }} ujian yang sedang aktif. <a routerLink="/student/exams">Kerjakan sekarang</a></p>
      }
      <div class="tiles">
        @for (s of d.stats | keyvalue; track s.key) { <div class="tile"><b>{{ s.value }}</b><span>{{ s.key }}</span></div> }
      </div>
      <h2>Menu cepat</h2>
      <div class="tiles">
        @for (a of actions[d.profile.role]; track a[0]) {
          <a class="tile action" [routerLink]="[base[d.profile.role], a[0]]"><i>{{ a[1] }}</i><strong>{{ a[2] }}</strong><span>{{ a[3] }}</span></a>
        }
      </div>
      @if (d.profile.role !== 'ADM') {
        <h2>{{ d.profile.role === 'GDS' ? 'Kelas yang diampu' : 'Kelas dan mata pelajaran' }}</h2>
        <table><tr><th>Kelas</th><th>Mata pelajaran</th><th>Pengampu</th></tr>
          @for (t of d.teaching; track $index) { <tr><td><span class="badge">{{ t.class }}</span></td><td>{{ t.subject }}</td><td>{{ t.teacher }}</td></tr> }
          @empty { <tr><td colspan="3" class="empty">📭 Belum ada kelas. Hubungi administrator.</td></tr> }
        </table>
        <h2>Jadwal ujian</h2>
        <table><tr><th>Ujian</th><th>Mulai</th><th>Selesai</th><th>Durasi</th><th>Status</th></tr>
          @for (e of d.exams; track e.id) {
            <tr><td><strong>{{ e.title }}</strong></td><td>{{ e.startAt | date: 'dd/MM/yy HH:mm' }}</td><td>{{ e.endAt | date: 'dd/MM/yy HH:mm' }}</td><td>{{ e.duration }} menit</td><td><span class="badge">{{ e.status }}</span></td></tr>
          } @empty { <tr><td colspan="5" class="empty">🗓️ Belum ada ujian terjadwal.</td></tr> }
        </table>
      }
    } @else if (!error()) { <p class="empty">⏳ Memuat dashboard…</p> }`,
})
export class Dashboard implements OnInit {
  data = signal<Data | null>(null);
  error = signal('');
  hello = greeting();
  today = new Date();
  actions = ACTIONS;
  base = BASE;
  private http = inject(HttpClient);
  ngOnInit() {
    this.http.get<Data>('/api/v1/me/dashboard').subscribe({ next: v => this.data.set(v), error: () => this.error.set('Gagal memuat dashboard.') });
  }
}

