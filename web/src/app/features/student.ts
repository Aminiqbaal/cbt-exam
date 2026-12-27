import { Component, HostListener, inject, OnDestroy, OnInit, signal } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { firstValueFrom } from 'rxjs';
import { RouterLink } from '@angular/router';

interface Question { id: string; text: string; options: string[]; order: number[]; audio: boolean; played: boolean }
interface Started { questions: Question[]; answers: Record<string, number>; secondsLeft: number }

@Component({
  selector: 'app-student',
  imports: [FormsModule, RouterLink],
  template: `
    @if (!examId) {
      <p role="status">{{ message() }}</p>
      <a routerLink="/student">Kembali ke dashboard</a>
      <h1>Ujian saya</h1>
      <p>Masukkan token dari dosen, lalu klik Mulai. Ujian langsung tampil layar penuh.</p>
      <input [(ngModel)]="token" placeholder="Token ujian" autocomplete="off" />
      @for (e of exams(); track e.id) { <section class="card"><h2>📝 {{ e.title }}</h2><span>⏱ {{ e.duration }} menit</span><button (click)="start(e.id)" [disabled]="!token.trim()">⛶ Mulai layar penuh</button></section> }
      @empty { <p>Belum ada ujian. Ujian muncul setelah guru menekan Terbitkan dan Anda terdaftar di kelas ujian tersebut.</p> }
      <h2>Nilai saya</h2>
      @for (r of results(); track $index) { <p>{{ r.title }}: {{ r.score }} @if (r.passScore) { <span class="badge">{{ r.score >= r.passScore ? 'LULUS' : 'TIDAK LULUS' }}</span> }</p> } @empty { <p>Belum ada nilai.</p> }
    } @else {
      <div class="exam notranslate" translate="no">
        @if (locked()) {
          <section class="lock">
            <h2>Ujian terkunci</h2>
            <p>Anda keluar dari layar penuh atau jendela ujian. Kejadian ini dicatat. Waktu tetap berjalan.</p>
            <p>Pelanggaran: {{ violations() }}</p>
            <button (click)="resume()">Kembali ke ujian</button>
          </section>
        } @else {
          <header><span>Soal {{ current() + 1 }} dari {{ questions().length }}</span><strong>⏱ {{ clock() }}</strong></header>
          <p role="status">{{ message() }}</p>
          <div class="cbt">
            <div>
              @for (q of [questions()[current()]]; track q.id) {
                <fieldset>
                  <div class="question" [innerHTML]="q.text"></div>
                  @if (q.audio) {
                    <button (click)="play(q)" [disabled]="q.played && !audio[q.id]">
                      {{ q.played && !audio[q.id] ? 'Audio sudah diputar' : '▶ Putar audio (satu kali)' }}</button>
                  }
                  @for (i of q.order; track i) {
                    <label class="option" [class.on]="answers[q.id] === i">
                      <input type="radio" [name]="q.id" [checked]="answers[q.id] === i" (change)="pick(q.id, i)" />
                      <b>{{ 'ABCDE'[$index] }}</b> {{ q.options[i] }}</label>
                  }
                </fieldset>
                <div class="nav">
                  <button (click)="go(current() - 1)" [disabled]="current() === 0">← Sebelumnya</button>
                  <button class="doubt" (click)="flag(q.id)">{{ flags[q.id] ? '★ Batal ragu' : '☆ Ragu-ragu' }}</button>
                  <button (click)="go(current() + 1)" [disabled]="current() === questions().length - 1">Berikutnya →</button>
                </div>
              }
            </div>
            <aside class="card">
              <strong>Nomor soal</strong>
              <div class="palette">
                @for (q of questions(); track q.id; let n = $index) {
                  <button [class.done]="answers[q.id] !== undefined" [class.doubt]="flags[q.id]" [class.now]="n === current()" (click)="go(n)">{{ n + 1 }}</button>
                }
              </div>
              <small>Terjawab {{ answered() }}/{{ questions().length }} · Pelanggaran {{ violations() }}</small>
              @if (confirming()) {
                <p>Kumpulkan sekarang? Jawaban tidak bisa diubah lagi.</p>
                <button (click)="submit(true)">Ya, kumpulkan</button> <button (click)="confirming.set(false)">Batal</button>
              } @else { <button (click)="confirming.set(true)">Selesai dan kumpulkan</button> }
            </aside>
          </div>
        }
      </div>
    }`,
  styles: `:host{display:grid;gap:1rem;max-width:68rem;margin:auto;padding:1rem} label{display:block;padding:.3rem} .exam{display:grid;gap:1rem;user-select:none;-webkit-user-select:none} header{position:sticky;top:0;display:flex;justify-content:space-between;background:#1e1b4b;color:#fff;padding:.7rem 1rem;border-radius:10px} .lock{text-align:center;padding:3rem 1rem} .cbt{display:grid;grid-template-columns:1fr 17rem;gap:1rem;align-items:start} @media (max-width:750px){.cbt{grid-template-columns:1fr}}
    fieldset{display:grid;gap:.6rem;margin:0} .question{font-size:1.15rem} .option{display:flex;gap:.7rem;align-items:center;border:2px solid var(--line);border-radius:10px;padding:.75rem;cursor:pointer}
    .option.on{border-color:var(--accent);background:#eef2ff} .nav{display:flex;justify-content:space-between;gap:.5rem;margin-top:1rem;flex-wrap:wrap}
    .palette{display:grid;grid-template-columns:repeat(5,1fr);gap:.4rem} .palette button{background:#fff;color:var(--ink);border:2px solid var(--line);padding:.4rem 0}
    .palette button.done{background:#0f766e;border-color:#0f766e;color:#fff} button.doubt, .palette button.doubt{background:#f59e0b;border-color:#f59e0b;color:#1f1300} .palette button.now{outline:3px solid #1e1b4b}`,
})
export class Student implements OnInit, OnDestroy {
  private http = inject(HttpClient);
  exams = signal<{ id: string; title: string; duration: number }[]>([]);
  questions = signal<Question[]>([]);
  results = signal<{ title: string; score: number; passScore?: number }[]>([]);
  message = signal('');
  clock = signal('');
  token = ''; examId = '';
  answers: Record<string, number> = {};
  private pending: Record<string, number> = {};
  private saving = false;
  private sending = false;
  private end = 0;
  private timer?: ReturnType<typeof setInterval>;

  ngOnInit() {
    this.http.get<{ title: string; score: number; passScore?: number }[]>('/api/v1/student/results').subscribe({
      next: v => this.results.set(v), error: () => this.message.set('Gagal memuat nilai.'),
    });
    this.http.get<{ id: string; title: string; duration: number }[]>('/api/v1/student/exams').subscribe({
      next: v => this.exams.set(v), error: () => this.message.set('Gagal memuat ujian.'),
    });
  }
  ngOnDestroy() { clearInterval(this.timer); }

  private url(path: string) { return `/api/v1/student/exams/${this.examId}/${path}`; }
  private get storeKey() { return `pending-${this.examId}`; }

  async start(id: string) {
    this.enterFullscreen(); // harus langsung dari klik pengguna
    try {
      const s = await firstValueFrom(this.http.post<Started>(`/api/v1/student/exams/${id}/start`, { token: this.token.trim() }));
      this.examId = id;
      this.pending = JSON.parse(sessionStorage.getItem(this.storeKey) ?? '{}');
      this.answers = { ...s.answers, ...this.pending };
      this.current.set(0);
      this.flags = {};
      this.questions.set(s.questions);
      this.end = Date.now() + s.secondsLeft * 1000;
      this.message.set('');
      this.timer = setInterval(() => this.tick(), 1000);
      this.away = false;
      this.update();
    } catch (e) {
      this.message.set((e as HttpErrorResponse).error?.error ?? 'Gagal memulai.');
    }
  }

  private tick() {
    const left = Math.max(0, Math.round((this.end - Date.now()) / 1000));
    this.clock.set(`${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`);
    if (left % 10 === 0) { this.flush(); this.sync(); }
  }

  // Server menentukan waktu resmi, termasuk tambahan waktu dan penghentian.
  private async sync() {
    if (this.sending) return;
    try {
      const s = await firstValueFrom(this.http.get<{ status: string; secondsLeft: number }>(this.url('status')));
      this.end = Date.now() + s.secondsLeft * 1000;
      if (s.status !== 'IN_PROGRESS' || s.secondsLeft === 0) await this.submit(false);
    } catch { /* coba lagi pada putaran berikutnya */ }
  }

  pick(q: string, a: number) {
    this.answers[q] = this.pending[q] = a;
    sessionStorage.setItem(this.storeKey, JSON.stringify(this.pending));
    this.flush();
  }

  // Satu pengiriman pada satu waktu agar urutan perubahan terjaga.
  private async flush() {
    if (this.saving) return;
    this.saving = true;
    try {
      for (let q = Object.keys(this.pending)[0]; q; q = Object.keys(this.pending)[0]) {
        const a = this.pending[q];
        await firstValueFrom(this.http.put(this.url('answers'), { questionId: q, answer: a }));
        if (this.pending[q] === a) delete this.pending[q];
        sessionStorage.setItem(this.storeKey, JSON.stringify(this.pending));
      }
      this.message.set('Semua jawaban tersimpan.');
    } catch {
      this.message.set('Belum tersimpan, akan dicoba lagi.');
    } finally {
      this.saving = false;
    }
  }

  async submit(ask: boolean) {
    if (this.sending) return;
    this.confirming.set(false);
    this.sending = true;
    await this.flush();
    if (ask && (this.saving || Object.keys(this.pending).length)) {
      this.message.set('Masih ada jawaban belum tersimpan. Periksa koneksi.');
      this.sending = false;
      return;
    }
    try {
      await firstValueFrom(this.http.post(this.url('submit'), {}));
      clearInterval(this.timer);
      Object.values(this.audio).forEach(a => a.pause());
      this.audio = {};
      sessionStorage.removeItem(this.storeKey);
      this.examId = '';
      this.locked.set(false);
      if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
      this.exams.set([]);
      this.message.set('Jawaban sudah dikumpulkan.');
    } catch {
      this.message.set('Gagal mengumpulkan. Coba lagi.');
    }
    this.sending = false;
  }

  audio: Record<string, HTMLAudioElement> = {};
  private loading = new Set<string>();

  // Server hanya memberikan audio satu kali; elemen audio tanpa kontrol jeda atau geser.
  async play(q: Question) {
    if (this.loading.has(q.id)) return;
    this.loading.add(q.id);
    try {
      if (!this.audio[q.id]) {
        const blob = await firstValueFrom(this.http.post(this.url(`audio/${q.id}`), null, { responseType: 'blob' }));
        const player = new Audio(URL.createObjectURL(blob));
        player.onended = () => { URL.revokeObjectURL(player.src); delete this.audio[q.id]; this.message.set('Audio selesai.'); };
        this.audio[q.id] = player;
        q.played = true;
      }
      if (this.audio[q.id].paused) await this.audio[q.id].play();
      this.message.set('Audio sedang diputar.');
    } catch {
      this.message.set(this.audio[q.id] ? 'Tekan tombol putar sekali lagi.' : 'Audio tidak bisa dimuat. Hubungi pengawas.');
    } finally {
      this.loading.delete(q.id);
    }
  }

  locked = signal(false);
  confirming = signal(false);
  violations = signal(0);
  private away = false;
  private lastReport = 0;

  current = signal(0);
  flags: Record<string, boolean> = {};
  go(n: number) { this.current.set(Math.max(0, Math.min(n, this.questions().length - 1))); }
  flag(id: string) { this.flags[id] = !this.flags[id]; }

  answered() { return Object.keys(this.answers).length; }

  private enterFullscreen() {
    document.documentElement.requestFullscreen?.()
      // Di Chrome, tombol Esc harus ditahan untuk keluar.
      .then(() => (navigator as any).keyboard?.lock?.(['Escape']))
      .catch(() => {});
  }
  private update() {
    this.locked.set(!!this.examId && (this.away || (document.fullscreenEnabled && !document.fullscreenElement)));
  }
  private violate(type: string) {
    if (!this.examId) return;
    this.update();
    // Satu kejadian bisa memicu beberapa event browser sekaligus.
    if (Date.now() - this.lastReport < 2000) return;
    this.lastReport = Date.now();
    this.violations.update(v => v + 1);
    this.report(type);
  }
  resume() { this.away = false; this.enterFullscreen(); this.update(); }

  @HostListener('window:blur') blurred() { if (this.examId) { this.away = true; this.violate('TAB_SWITCH'); } }
  @HostListener('window:beforeunload', ['$event']) leaving(e: Event) { if (this.examId) e.preventDefault(); }
  @HostListener('document:copy', ['$event'])
  @HostListener('document:cut', ['$event'])
  @HostListener('document:paste', ['$event'])
  @HostListener('document:contextmenu', ['$event'])
  @HostListener('document:dragstart', ['$event'])
  block(e: Event) { if (this.examId) e.preventDefault(); }
  @HostListener('document:keydown', ['$event']) keys(e: KeyboardEvent) {
    if (this.examId && (e.key === 'F12' || ((e.ctrlKey || e.metaKey) && 'acfpsuvx'.includes(e.key.toLowerCase())))) e.preventDefault();
  }

  private report(type: string) {
    if (!this.examId) return;
    this.http.post<{ terminated: boolean }>(this.url('violations'), { type }).subscribe({
      next: r => { if (r.terminated) this.submit(false).then(() => this.message.set('Ujian dihentikan: batas pelanggaran tercapai.')); },
      error: () => {},
    });
  }
  @HostListener('document:visibilitychange') hidden() { if (document.hidden && this.examId) { this.away = true; this.violate('TAB_SWITCH'); } }
  @HostListener('document:fullscreenchange') screen() {
    if (!document.fullscreenElement) this.violate('EXIT_FULLSCREEN');
    this.update();
  }
}
