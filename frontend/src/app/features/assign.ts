import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';

interface Item { id: string; name: string; email: string; role: string; active: boolean }
interface Overview {
  assignments: { teacher: string; class: string; subject: string; createdAt?: string }[];
  members: { class: string; name: string; email: string }[];
  students: Item[];
}

@Component({
  selector: 'app-assign',
  imports: [FormsModule, DatePipe],
  template: `
    <h1>{{ admin ? 'Penugasan' : 'Kelas dan siswa' }}</h1>
    <p role="status">{{ message() }}</p>
    <div class="grid">
      @if (admin) {
        <section class="card">
          <h2>🧑‍🏫 Tugaskan guru mengajar</h2>
          <select [(ngModel)]="teacher" aria-label="Guru"><option value="">Pilih guru</option>
            @for (u of teachers(); track u.id) { <option [value]="u.email">{{ u.name }} ({{ u.email }})</option> }</select>
          <select [(ngModel)]="teachClass" aria-label="Kelas"><option value="">Pilih kelas</option>
            @for (c of classes(); track c.id) { <option [value]="c.id">{{ c.name }}</option> }</select>
          <select [(ngModel)]="subject" aria-label="Mata pelajaran"><option value="">Pilih mata pelajaran</option>
            @for (s of subjects(); track s.id) { <option [value]="s.id">{{ s.name }}</option> }</select>
          <button (click)="assign()" [disabled]="!teacher || !teachClass || !subject">Tugaskan</button>
        </section>
      }
      <section class="card">
        <h2>➕ Tambah mahasiswa baru</h2>
        <input [(ngModel)]="fresh.name" placeholder="Nama lengkap" />
        <input [(ngModel)]="fresh.email" type="email" placeholder="Email" />
        <input [(ngModel)]="fresh.password" type="password" placeholder="Password awal (min. 8)" autocomplete="new-password" />
        <select [(ngModel)]="freshClass" aria-label="Kelas mahasiswa baru"><option value="">Tanpa kelas dulu</option>
          @for (c of classes(); track c.id) { <option [value]="c.id">{{ c.name }}</option> }</select>
        <button (click)="addStudent()" [disabled]="!fresh.name || !fresh.email || fresh.password.length < 8">Buat akun mahasiswa</button>
      </section>
      <section class="card">
        <h2>🧑‍🎓 Masukkan siswa ke kelas</h2>
        @if (!admin && !classes().length) { <p>Anda belum mendapat penugasan. Hubungi administrator.</p> }
        <select [(ngModel)]="student" aria-label="Siswa"><option value="">Pilih siswa</option>
          @for (u of data()?.students; track u.id) { @if (u.active) { <option [value]="u.email">{{ u.name }} ({{ u.email }})</option> } }</select>
        <select [(ngModel)]="studentClass" aria-label="Kelas siswa"><option value="">Pilih kelas</option>
          @for (c of classes(); track c.id) { <option [value]="c.id">{{ c.name }}</option> }</select>
        <button (click)="enroll()" [disabled]="!student || !studentClass">Masukkan ke kelas</button>
      </section>
    </div>
    <h2>Riwayat penugasan</h2>
    <table><tr><th>Guru</th><th>Kelas</th><th>Mata pelajaran</th><th>Ditugaskan</th></tr>
      @for (a of data()?.assignments; track $index) {
        <tr><td>{{ a.teacher }}</td><td><span class="badge">{{ a.class }}</span></td><td>{{ a.subject }}</td><td>{{ a.createdAt | date: 'dd/MM/yy HH:mm' }}</td></tr>
      } @empty { <tr><td colspan="4">Belum ada penugasan.</td></tr> }
    </table>
    <h2>Anggota kelas</h2>
    <table><tr><th>Kelas</th><th>Nama siswa</th><th>Email</th></tr>
      @for (m of data()?.members; track $index) { <tr><td><span class="badge">{{ m.class }}</span></td><td>{{ m.name }}</td><td>{{ m.email }}</td></tr> }
      @empty { <tr><td colspan="3">Belum ada siswa di kelas.</td></tr> }
    </table>`,
})
export class Assign implements OnInit {
  private http = inject(HttpClient);
  admin = location.pathname.startsWith('/admin');
  data = signal<Overview | null>(null);
  teachers = signal<Item[]>([]);
  classes = signal<Item[]>([]);
  subjects = signal<Item[]>([]);
  message = signal('');
  teacher = ''; teachClass = ''; subject = ''; student = ''; studentClass = '';

  private get<T>(path: string, after = '') {
    return firstValueFrom(this.http.get<T>(`/api/v1/${path}`, { params: { after } }));
  }

  async ngOnInit() {
    try {
      await this.refresh();
      this.classes.set(await this.get<Item[]>('classes'));
      if (!this.admin) return;
      this.subjects.set(await this.get<Item[]>('subjects'));
      const users: Item[] = [];
      let page: Item[];
      do {
        page = await this.get<Item[]>('manage/users', users.at(-1)?.id);
        users.push(...page);
      } while (page.length === 20);
      this.teachers.set(users.filter(u => u.role === 'GDS' && u.active));
    } catch {
      this.message.set('Gagal memuat data. Pastikan backend terbaru sudah berjalan.');
    }
  }
  private async refresh() { this.data.set(await this.get<Overview>('assignments')); }
  private send(path: string, body: object, done: string) {
    this.http.post(`/api/v1/${path}`, body).subscribe({
      next: () => { this.message.set(done); this.refresh().catch(() => this.message.set('Tersimpan, tetapi daftar gagal dimuat ulang.')); },
      error: e => this.message.set(e.error?.error ?? 'Gagal menyimpan.'),
    });
  }
  fresh = { name: '', email: '', password: '' };
  freshClass = '';
  addStudent() {
    const email = this.fresh.email, classId = this.freshClass;
    this.http.post('/api/v1/students', this.fresh).subscribe({
      next: () => {
        this.fresh = { name: '', email: '', password: '' };
        if (classId) this.send('enroll', { email, classId }, 'Akun dibuat dan dimasukkan ke kelas.');
        else { this.message.set('Akun mahasiswa dibuat.'); this.refresh().catch(() => {}); }
      },
      error: e => this.message.set(e.error?.error ?? 'Gagal membuat akun.'),
    });
  }
  assign() { this.send('assignments', { email: this.teacher, classId: this.teachClass, subjectId: this.subject }, 'Guru berhasil ditugaskan.'); }
  enroll() { this.send('enroll', { email: this.student, classId: this.studentClass }, 'Siswa berhasil dimasukkan ke kelas.'); }
}
