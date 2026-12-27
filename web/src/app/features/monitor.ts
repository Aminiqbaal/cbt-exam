import { Component, inject, input, OnDestroy, OnInit, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';

interface Row { userId: string; name: string; status: string; answered: number; violations: number; score?: number; published?: boolean }

@Component({
  selector: 'app-monitor',
  template: `
    <h1>Monitoring ujian</h1>
    <p role="status">{{ message() }}</p>
    <div class="tiles">
      <div class="tile"><b>{{ rows().length }}</b><span>Peserta mulai</span></div>
      <div class="tile"><b>{{ total('IN_PROGRESS') }}</b><span>Sedang ujian</span></div>
      <div class="tile"><b>{{ rows().length - total('IN_PROGRESS') }}</b><span>Selesai</span></div>
    </div><br />
    <table>
      <tr><th>Peserta</th><th>Status</th><th>Terjawab</th><th>Pelanggaran</th><th>Nilai</th><th>Aksi</th></tr>
      @for (r of rows(); track r.userId) {
        <tr><td>{{ r.name }}</td><td>{{ r.status }}</td><td>{{ r.answered }}</td><td>{{ r.violations }}</td><td>{{ r.score }}</td>
          <td>
            <button (click)="show(r)">🔍 Lihat jawaban</button>
            @if (r.status === 'IN_PROGRESS') {
              <button (click)="extend(r)">+5 menit</button> <button (click)="stop(r)">Hentikan</button>
            } @else { <button (click)="grade(r)">Ubah nilai</button> }
          </td></tr>
      } @empty { <tr><td colspan="6" class="empty">{{ loaded() ? 'Belum ada peserta.' : '⏳ Memuat data peserta…' }}</td></tr> }
    </table>
    <p><button (click)="publish()">Publikasikan nilai</button></p>
    @if (who()) {
      <h2>Jawaban {{ who() }}: {{ count('right') }} benar, {{ count('wrong') }} salah, {{ count('empty') }} kosong</h2>
      @for (a of detail(); track $index) {
        <section class="card" [class.bad]="a.chosen !== a.key">
          <strong>Soal {{ $index + 1 }}: {{ a.chosen === a.key ? '✅ Benar' : a.chosen < 0 ? '⚪ Kosong' : '❌ Salah' }}</strong>
          <div [innerHTML]="a.text || '(Soal audio)'"></div>
          @for (o of a.options; track $index) {
            <div [class.right]="a.key === $index">{{ 'ABCDE'[$index] }}. {{ o }}
              @if (a.chosen === $index) { <em>(jawaban siswa)</em> } @if (a.key === $index) { ✓ kunci }</div>
          }
        </section>
      }
    }`,
  styles: `:host{display:block;padding:1rem;overflow-x:auto} td,th{padding:.4rem .8rem;text-align:left} td button{margin:.15rem} .card{max-width:none;border-left:5px solid #0f766e} .card.bad{border-left-color:#dc2626} .right{color:#0f766e;font-weight:600}`,
})
export class Monitor implements OnInit, OnDestroy {
  id = input.required<string>();
  rows = signal<Row[]>([]);
  loaded = signal(false);
  message = signal('');
  private http = inject(HttpClient);
  private timer?: ReturnType<typeof setInterval>;

  ngOnInit() { this.load(); this.timer = setInterval(() => this.load(), 10000); }
  ngOnDestroy() { clearInterval(this.timer); }

  private get url() { return `/api/v1/monitoring/exams/${this.id()}`; }
  load() {
    this.http.get<Row[]>(this.url).subscribe({ next: v => { this.rows.set(v); this.loaded.set(true); }, error: () => this.message.set('Gagal memuat.') });
  }
  private act(method: string, path: string, body: object = {}) {
    this.http.request(method, this.url + path, { body }).subscribe({
      next: () => { this.message.set('Berhasil.'); this.load(); },
      error: e => this.message.set(e.error?.error ?? 'Gagal.'),
    });
  }
  who = signal('');
  detail = signal<{ text: string; options: string[]; key: number; chosen: number }[]>([]);
  show(r: Row) {
    this.who.set('');
    this.http.get<{ text: string; options: string[]; key: number; chosen: number }[]>(`${this.url}/sessions/${r.userId}/answers`).subscribe({
      next: v => { this.detail.set(v); this.who.set(r.name); },
      error: () => this.message.set('Gagal memuat jawaban.'),
    });
  }
  count(kind: 'right' | 'wrong' | 'empty') {
    return this.detail().filter(a => (a.chosen === a.key ? 'right' : a.chosen < 0 ? 'empty' : 'wrong') === kind).length;
  }
  total(status: string) { return this.rows().filter(r => r.status === status).length; }
  extend(r: Row) { this.act('POST', `/sessions/${r.userId}/extend`, { minutes: 5 }); }
  stop(r: Row) { if (confirm(`Hentikan sesi ${r.name}?`)) this.act('POST', `/sessions/${r.userId}/terminate`); }
  grade(r: Row) {
    const score = prompt('Nilai baru (0-100)');
    if (!score?.trim()) return;
    const reason = prompt('Alasan perubahan');
    if (reason) this.act('PATCH', `/sessions/${r.userId}/score`, { score: Number(score), reason });
  }
  publish() { if (confirm('Publikasikan nilai ke siswa?')) this.act('POST', '/publish-results'); }
}
