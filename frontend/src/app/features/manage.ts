import { Component, inject, OnInit, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../core/auth';

interface Item { id: string; code?: string; email?: string; role?: string; name: string; active: boolean }

@Component({
  selector: 'app-manage',
  imports: [FormsModule],
  template: `
    <h1>Kelola data</h1>
    <div class="toolbar">
      @for (r of resources; track r[0]) { <button type="button" [class.off]="res !== r[0]" (click)="res = r[0]; message.set(''); load()">{{ r[1] }}</button> }
    </div>
    <form class="card wide" #f="ngForm" (ngSubmit)="create()">
      <input name="name" [(ngModel)]="draft.name" required placeholder="Nama" />
      @if (res === 'users') {
        <input name="email" type="email" [(ngModel)]="draft.email" required placeholder="Email" />
        <input name="password" type="password" [(ngModel)]="draft.password" required minlength="8" placeholder="Password awal" />
        <select name="role" [(ngModel)]="draft.role"><option value="STM">Siswa</option><option value="GDS">Guru</option><option value="ADM">Admin</option></select>
      } @else {
        <input name="code" [(ngModel)]="draft.code" required placeholder="Kode" />
      }
      <button [disabled]="f.invalid || busy()">Tambah</button>
    </form>
    <p role="status">{{ message() }}</p>
    <table>
      <tr><th>{{ res === 'users' ? 'Email' : 'Kode' }}</th><th>Nama</th><th>{{ res === 'users' ? 'Role' : '' }}</th><th>Aksi</th></tr>
      @for (i of items(); track i.id) {
        <tr><td><span class="badge">{{ i.code || i.email }}</span></td><td>{{ i.name }}</td><td>{{ i.role }}</td>
          <td><button (click)="edit(i)">✏️ Edit</button> @if (res === 'users') { <button (click)="resetPassword(i)">🔑 Reset password</button> } <button (click)="toggle(i)">{{ i.active ? 'Nonaktifkan' : 'Aktifkan' }}</button></td></tr>
      } @empty { <tr><td>{{ busy() ? 'Memuat…' : 'Belum ada data.' }}</td></tr> }
    </table>
    @if (more()) { <button (click)="load(true)">Muat lagi</button> }`,
  styles: `:host{display:block;padding:1rem;overflow-x:auto} form{display:flex;flex-wrap:wrap;gap:.6rem;margin:0 0 1rem} .wide{max-width:none} .toolbar button.off{background:#fff;color:#3730a3} td{padding:.4rem .8rem}`,
})
export class Manage implements OnInit {
  private http = inject(HttpClient);
  resources = [['users', 'Pengguna'], ['academic_years', 'Tahun akademik'], ['semesters', 'Semester'],
    ['faculties', 'Fakultas'], ['study_programs', 'Program studi'], ['departments', 'Jurusan'],
    ['classes', 'Kelas'], ['subjects', 'Mata pelajaran']];
  res = 'users';
  draft = { name: '', code: '', email: '', password: '', role: 'STM' };
  items = signal<Item[]>([]);
  busy = signal(false);
  more = signal(false);
  message = signal('');

  ngOnInit() { this.load(); }

  load(next = false) {
    const res = this.res;
    const after = next ? this.items().at(-1)?.id ?? '' : '';
    if (!next) this.items.set([]);
    this.busy.set(true);
    this.http.get<Item[]>(`/api/v1/manage/${res}`, { params: { after } }).subscribe({
      next: page => {
        if (res !== this.res) return;
        this.items.update(old => [...old, ...page]);
        this.more.set(page.length === 20);
        this.busy.set(false);
      },
      error: () => this.fail('Gagal memuat data.'),
    });
  }

  create() {
    this.busy.set(true);
    this.http.post(`/api/v1/manage/${this.res}`, this.draft).subscribe({
      next: () => {
        this.draft = { name: '', code: '', email: '', password: '', role: 'STM' };
        this.message.set('Data ditambahkan.');
        this.load();
      },
      error: e => this.fail(e.error?.error ?? 'Gagal menambah data.'),
    });
  }

  private auth = inject(AuthService);
  edit(item: Item) {
    const name = prompt('Nama', item.name ?? '')?.trim();
    if (!name) return;
    let code = item.code;
    if (this.res !== 'users') {
      code = prompt('Kode', item.code ?? '')?.trim();
      if (!code) return;
    }
    this.http.put(`/api/v1/manage/${this.res}/${item.id}`, { name, code }).subscribe({
      next: () => { this.message.set('Perubahan disimpan.'); this.load(); },
      error: e => this.fail(e.error?.error ?? 'Gagal menyimpan.'),
    });
  }
  async resetPassword(item: Item) {
    if (!confirm(`Kirim email reset password ke ${item.email}?`)) return;
    try { await this.auth.reset(item.email!); this.message.set('Email reset password dikirim.'); }
    catch { this.message.set('Gagal mengirim email.'); }
  }

  toggle(item: Item) {
    if (!confirm(`Ubah status ${item.name}?`)) return;
    this.http.patch(`/api/v1/manage/${this.res}/${item.id}`, { active: !item.active }).subscribe({
      next: () => this.load(),
      error: e => this.fail(e.error?.error ?? 'Gagal mengubah status.'),
    });
  }

  private fail(text: string) { this.message.set(text); this.busy.set(false); }
}
