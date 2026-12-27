import { Component, inject, OnInit, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../core/auth';

interface Student { id: string; name: string; email: string; active: boolean; identityNumber?: string }

@Component({
  selector: 'app-students',
  imports: [FormsModule],
  template: `
    <h1>Data mahasiswa</h1>
    <p role="status">{{ message() }}</p>
    <section class="card wide">
      <h2>➕ Tambah mahasiswa baru</h2>
      <input [(ngModel)]="fresh.name" placeholder="Nama lengkap" />
      <input [(ngModel)]="fresh.email" type="email" placeholder="Email" />
      <input [(ngModel)]="fresh.password" type="password" placeholder="Password awal (min. 8)" autocomplete="new-password" />
      <button (click)="add()" [disabled]="!fresh.name || !fresh.email || fresh.password.length < 8">Tambah mahasiswa</button>
    </section>
    <input [(ngModel)]="query" placeholder="🔍 Cari nama, email, atau NIM" aria-label="Cari mahasiswa" />
    <table>
      <tr><th>Nama</th><th>Email</th><th>NIM</th><th>Status</th><th>Aksi</th></tr>
      @for (s of filtered(); track s.id) {
        <tr><td>{{ s.name }}</td><td>{{ s.email }}</td><td>{{ s.identityNumber }}</td>
          <td><span class="badge">{{ s.active ? 'Aktif' : 'Nonaktif' }}</span></td>
          <td><button (click)="rename(s)">✏️ Edit</button> <button (click)="reset(s)">🔑 Reset password</button>
            <button (click)="toggle(s)">{{ s.active ? 'Nonaktifkan' : 'Aktifkan' }}</button></td></tr>
      } @empty { <tr><td colspan="5" class="empty">Belum ada mahasiswa.</td></tr> }
    </table>`,
  styles: `:host{display:grid;gap:1rem;padding:1rem 0} .wide{max-width:34rem} td button{margin:.15rem}`,
})
export class Students implements OnInit {
  private http = inject(HttpClient);
  private auth = inject(AuthService);
  students = signal<Student[]>([]);
  message = signal('');
  fresh = { name: '', email: '', password: '' };
  query = '';
  private fail = (e: { error?: { error?: string } }) => this.message.set(e.error?.error ?? 'Gagal. Pastikan backend terbaru berjalan.');

  ngOnInit() { this.load(); }
  load() { this.http.get<Student[]>('/api/v1/students').subscribe({ next: v => this.students.set(v), error: this.fail }); }
  filtered() {
    const q = this.query.toLowerCase();
    return this.students().filter(s => `${s.name} ${s.email} ${s.identityNumber ?? ''}`.toLowerCase().includes(q));
  }
  private done(text: string) { this.message.set(text); this.load(); }
  add() {
    this.http.post('/api/v1/students', this.fresh).subscribe({
      next: () => { this.fresh = { name: '', email: '', password: '' }; this.done('Mahasiswa ditambahkan.'); }, error: this.fail,
    });
  }
  private update(s: Student, body: object) {
    this.http.put(`/api/v1/students/${s.id}`, body).subscribe({ next: () => this.done('Perubahan disimpan.'), error: this.fail });
  }
  rename(s: Student) {
    const name = prompt('Nama mahasiswa', s.name)?.trim();
    if (name) this.update(s, { name });
  }
  toggle(s: Student) { if (confirm(`${s.active ? 'Nonaktifkan' : 'Aktifkan'} akun ${s.name}?`)) this.update(s, { active: !s.active }); }
  async reset(s: Student) {
    if (!confirm(`Kirim email reset password ke ${s.email}?`)) return;
    try { await this.auth.reset(s.email); this.message.set('Email reset password dikirim.'); }
    catch { this.message.set('Gagal mengirim email.'); }
  }
}
