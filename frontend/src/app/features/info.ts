import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';

interface Entry { id: string; title?: string; message?: string; action?: string; target?: string; userId?: string; createdAt: string }

@Component({
  selector: 'app-info',
  imports: [FormsModule, DatePipe],
  template: `
    <h1>{{ institution() || 'Informasi' }}</h1>
    <p role="status">{{ status() }}</p>
    <h2>Pengumuman</h2>
    @for (a of news(); track a.id) { <article class="card wide"><h2>📣 {{ a.title }}</h2><small>{{ a.createdAt | date: 'dd/MM/yyyy HH:mm' }}</small><div>{{ a.message }}</div></article> }
    @empty { <p class="card wide empty">📭 Belum ada pengumuman.</p> }
    @if (!student) {
      <section class="card wide">
      <h2>Buat pengumuman</h2>
      <input [(ngModel)]="title" placeholder="Judul" />
      <textarea [(ngModel)]="message" placeholder="Isi pengumuman"></textarea>
      <button (click)="announce()">Terbitkan pengumuman</button>
      </section>
    }
    @if (admin) {
      <h2>Nama lembaga</h2>
      <input [(ngModel)]="name" aria-label="Nama lembaga" /> <button (click)="save()">Simpan</button>
      <h2>Audit log (50 terbaru)</h2>
      @for (l of logs(); track l.id) { <div>{{ l.createdAt | date: 'medium' }} {{ l.action }} {{ l.target }} oleh {{ l.userId }}</div> }
    }`,
  styles: `:host{display:grid;gap:.5rem;max-width:52rem;padding:1rem 0;overflow-wrap:anywhere} .wide{max-width:none;margin:0}`,
})
export class Info implements OnInit {
  private http = inject(HttpClient);
  admin = location.pathname.startsWith('/admin');
  student = location.pathname.startsWith('/student');
  news = signal<Entry[]>([]);
  logs = signal<Entry[]>([]);
  institution = signal('');
  status = signal('');
  title = ''; message = ''; name = '';
  private error = () => this.status.set('Gagal memproses. Coba lagi.');

  ngOnInit() { this.load(); }
  load() {
    this.http.get<Entry[]>('/api/v1/announcements').subscribe({ next: v => this.news.set(v), error: this.error });
    this.http.get<{ institution?: string }>('/api/v1/settings').subscribe({
      next: v => { this.name = v.institution ?? ''; this.institution.set(this.name); }, error: this.error,
    });
    if (this.admin) this.http.get<Entry[]>('/api/v1/audit-logs').subscribe({ next: v => this.logs.set(v), error: this.error });
  }
  announce() {
    this.http.post('/api/v1/announcements', { title: this.title, message: this.message }).subscribe({
      next: () => { this.title = this.message = ''; this.load(); }, error: this.error,
    });
  }
  save() {
    this.http.put('/api/v1/settings', { institution: this.name }).subscribe({ next: () => this.load(), error: this.error });
  }
}
