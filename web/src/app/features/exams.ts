import { Component, inject, OnInit, signal, WritableSignal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Editor } from './editor';

interface Item { id: string; name?: string }
interface Question { id: string; subjectId: string; text: string; options: string[]; answer: number; audioId?: string; hideText?: boolean }
interface Exam { id: string; title: string; status: string; token?: string; duration: number; penalty?: number; startAt: string; endAt: string }

@Component({
  selector: 'app-exams',
  imports: [FormsModule, RouterLink, Editor],
  template: `
    <header class="hero"><h1>📝 Computer Based Test</h1>Kelola bank soal, susun ujian, dan pantau peserta.</header>
    <nav class="tabs">
      @for (t of tabs; track t) { <button [class.active]="tab() === t" (click)="tab.set(t)">{{ t }}</button> }
      <label>Mata pelajaran <select [(ngModel)]="subjectId" (change)="picked = {}">
        @for (s of subjects(); track s.id) { <option [value]="s.id">{{ s.name }}</option> }
      </select></label>
    </nav>
    <p role="status">{{ message() }}</p>

    <div [hidden]="tab() !== 'Bank soal'">
      <section class="card wide">
        <h2>{{ editing() ? '✏️ Edit soal' : 'Soal pilihan ganda baru' }}</h2>
        <app-editor [(value)]="text" />
        <label>🎙️ Audio soal (opsional, maks. 10 MB) <input #file type="file" accept="audio/*" (change)="upload(file)" /></label>
        @if (audioUrl()) {
          <audio controls [src]="audioUrl()"></audio>
          <label><input type="checkbox" [(ngModel)]="hideText" /> Listening: sembunyikan teks soal dari siswa</label>
          <button (click)="clearAudio()">Lepas audio</button>
        }
        <div class="toolbar"><button type="button" (click)="trueFalse()">Jadikan Benar/Salah</button></div>
        <strong>Pilihan jawaban (klik lingkaran untuk menentukan kunci)</strong>
        @for (o of options; track $index) {
          <div class="choice" [class.key]="answer === $index">
            <input type="radio" name="answer" [value]="$index" [(ngModel)]="answer" aria-label="Kunci jawaban" />
            <b>{{ 'ABCD'[$index] }}</b><input [(ngModel)]="options[$index]" placeholder="Isi pilihan" />
            @if (answer === $index) { <span class="badge">✓ Kunci</span> }
          </div>
        }
        <button (click)="addQuestion()" [disabled]="uploading()">{{ uploading() ? 'Mengunggah audio…' : editing() ? 'Simpan perubahan' : 'Simpan soal' }}</button>
        @if (editing()) {
          <button (click)="addQuestion(true)">Simpan sebagai soal baru</button>
          <button (click)="resetForm()">Batal edit</button>
        }
      </section>
      <h2>Daftar soal</h2>
      @for (q of mine(); track q.id; let n = $index) {
        <section class="card wide">
          <strong>Soal {{ n + 1 }} @if (q.audioId) { 🔊 }</strong>
          <div class="q" [innerHTML]="q.text || '(Soal audio)'"></div>
          @for (o of q.options; track $index) {
            <div [class.right]="q.answer === $index">{{ 'ABCDE'[$index] }}. {{ o }} @if (q.answer === $index) { ✓ }</div>
          }
          <div class="actions"><button (click)="editQuestion(q)">✏️ Edit</button><button class="danger" (click)="removeQuestion(q)">🗑 Hapus</button></div>
        </section>
      } @empty { <p>Belum ada soal untuk mata pelajaran ini.</p> }
    </div>

    @if (tab() === 'Buat ujian') {
      <section class="card wide">
        <h2>Ujian baru</h2>
        <label class="field">Nama ujian <input [(ngModel)]="title" /></label>
        <label class="field">Kelas <select [(ngModel)]="classId">
          @for (c of classes(); track c.id) { <option [value]="c.id">{{ c.name }}</option> }
        </select></label>
        <label class="field">Durasi (menit) <input type="number" [(ngModel)]="duration" min="1" /></label>
        <label class="field">Mulai <input type="datetime-local" [(ngModel)]="startAt" /></label>
        <label class="field">Selesai <input type="datetime-local" [(ngModel)]="endAt" /></label>
        <label class="field">Jawaban salah <select [(ngModel)]="penalty">
          <option [ngValue]="0">Tidak mengurangi nilai</option>
          <option [ngValue]="0.25">Kurangi ¼ nilai soal</option>
          <option [ngValue]="0.5">Kurangi ½ nilai soal</option>
          <option [ngValue]="1">Kurangi 1 nilai soal</option>
        </select></label>
        <label class="field">KKM (nilai minimal lulus, 0 = tidak dipakai) <input type="number" [(ngModel)]="passScore" min="0" max="100" /></label>
        <label class="field">Batas pelanggaran sebelum ujian dihentikan (0 = tanpa batas) <input type="number" [(ngModel)]="maxViolations" min="0" max="50" /></label>
        <label><input type="checkbox" [(ngModel)]="shuffle" /> Acak urutan soal dan pilihan jawaban</label>
        <label class="field">Token ujian (4-12 huruf/angka) <input [(ngModel)]="token" maxlength="12" /></label>
        <strong>Pilih soal: {{ selected().length }} dipilih</strong>
        <div><button (click)="pickAll()">Pilih semua soal</button></div>
        @for (q of mine(); track q.id) {
          <label class="choice"><input type="checkbox" [(ngModel)]="picked[q.id]" /><span class="q" [innerHTML]="q.text || '(Soal audio)'"></span></label>
        } @empty { <p>Buat soal dulu di tab Bank soal.</p> }
        <button (click)="addExam()">Simpan dan terbitkan</button>
      </section>
    }

    @if (tab() === 'Daftar ujian') {
      <table><tr><th>Ujian</th><th>Durasi</th><th>Status</th><th>Token</th><th>Aksi</th></tr>
        @for (e of exams(); track e.id) {
          <tr><td>{{ e.title }}</td><td>{{ e.duration }} menit</td><td><span class="badge">{{ e.status }}</span></td><td><strong>{{ e.token }}</strong></td>
            <td><div class="actions">
              @if (e.status === 'DRAFT') { <button (click)="publish(e.id)">🚀 Terbitkan</button> }
              <a class="btn" [routerLink]="['../monitor', e.id]">👁 Pantau peserta</a>
              <a class="btn alt" [routerLink]="['../report', e.id]">📊 Laporan</a>
              <button (click)="openSchedule(e)">🗓 Ubah jadwal</button>
              <button class="danger" (click)="removeExam(e)">🗑 Hapus</button>
            </div></td></tr>
        } @empty { <tr><td colspan="5">Belum ada ujian.</td></tr> }
      </table>
      @if (scheduling(); as s) {
        <section class="card">
          <h2>Ubah jadwal: {{ s.title }}</h2>
          <label class="field">Mulai <input type="datetime-local" [(ngModel)]="newStart" /></label>
          <label class="field">Selesai <input type="datetime-local" [(ngModel)]="newEnd" /></label>
          <label class="field">Durasi (menit) <input type="number" [(ngModel)]="newDuration" min="1" /></label>
          <button (click)="saveSchedule(s.id)">Simpan jadwal</button> <button (click)="scheduling.set(null)">Batal</button>
        </section>
      }
    }`,
  styles: `:host{display:block;padding:1rem;max-width:62rem} audio{width:100%} .wide{max-width:none}
    .tabs{display:flex;gap:.5rem;flex-wrap:wrap;align-items:center;margin-bottom:1rem} .tabs label{margin-left:auto}
    .tabs button:not(.active){background:#fff;color:#3730a3} .field{display:grid;gap:.25rem}
    .choice{display:flex;gap:.7rem;align-items:center;border:2px solid var(--line);border-radius:10px;padding:.6rem}
    .choice input:not([type=radio]):not([type=checkbox]){flex:1} .choice.key{border-color:#0f766e;background:#ecfdf5}
    .right{color:#0f766e;font-weight:600} main button.danger,.actions .danger{background:#dc2626} .actions{display:flex;gap:.5rem;flex-wrap:wrap}
    .btn{background:var(--accent);color:#fff;text-decoration:none;border-radius:8px;padding:.5rem 1rem} .btn.alt{background:#0f766e}`,
})
export class Exams implements OnInit {
  private http = inject(HttpClient);
  tabs = ['Bank soal', 'Buat ujian', 'Daftar ujian'];
  tab = signal('Bank soal');
  subjects = signal<Item[]>([]);
  classes = signal<Item[]>([]);
  questions = signal<Question[]>([]);
  exams = signal<Exam[]>([]);
  message = signal('');
  audioUrl = signal('');
  uploading = signal(false);
  text = signal('');
  subjectId = ''; classId = ''; title = ''; startAt = ''; endAt = ''; token = ''; audioId = '';
  options = ['', '', '', ''];
  answer = 0;
  duration = 60;
  penalty = 0.25;
  passScore = 70;
  maxViolations = 5;
  shuffle = true;
  hideText = true;
  picked: Record<string, boolean> = {};

  ngOnInit() {
    const local = (ms: number) => new Date(ms - new Date().getTimezoneOffset() * 60000).toISOString().slice(0, 16);
    this.startAt = local(Date.now());
    this.endAt = local(Date.now() + 2 * 3600000);
    this.load('subjects', this.subjects, v => (this.subjectId ||= v[0]?.id ?? ''));
    this.load('classes', this.classes, v => (this.classId ||= v[0]?.id ?? ''));
    this.load('question-bank', this.questions);
    this.load('exams', this.exams);
  }
  private load<T>(path: string, target: WritableSignal<T[]>, then?: (v: T[]) => void) {
    this.http.get<T[]>(`/api/v1/${path}`).subscribe({
      next: v => { target.set(v); then?.(v); },
      error: () => this.message.set('Gagal memuat data. Pastikan backend terbaru berjalan.'),
    });
  }
  private fail = (e: { error?: { error?: string } }) => this.message.set(e.error?.error ?? 'Gagal menyimpan.');

  mine() { return this.questions().filter(q => q.subjectId === this.subjectId); }
  selected() { return this.mine().filter(q => this.picked[q.id]).map(q => q.id); }
  pickAll() { for (const q of this.mine()) this.picked[q.id] = true; }

  upload(input: HTMLInputElement) {
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    this.clearAudio();
    this.uploading.set(true);
    this.http.post<{ id: string }>('/api/v1/audio', file).subscribe({
      next: r => { this.audioId = r.id; this.audioUrl.set(URL.createObjectURL(file)); this.uploading.set(false); },
      error: e => { this.uploading.set(false); this.fail(e); },
    });
  }
  clearAudio() {
    if (this.audioUrl()) URL.revokeObjectURL(this.audioUrl());
    this.audioUrl.set('');
    this.audioId = '';
  }
  editing = signal('');
  addQuestion(asNew = false) {
    const id = asNew ? '' : this.editing();
    const body = { subjectId: this.subjectId, text: this.text(), options: this.options.filter((o, i) => i < 4 || o), answer: this.answer, audioId: this.audioId, hideText: this.hideText };
    (id ? this.http.put(`/api/v1/questions/${id}`, body) : this.http.post('/api/v1/questions', body)).subscribe({
      next: () => { this.resetForm(); this.message.set('Soal tersimpan.'); this.load('question-bank', this.questions); },
      error: this.fail,
    });
  }
  trueFalse() { this.options = ['Benar', 'Salah']; this.answer = 0; }
  resetForm() {
    this.editing.set(''); this.clearAudio(); this.text.set(''); this.options = ['', '', '', '']; this.answer = 0; this.hideText = true;
  }
  editQuestion(q: Question) {
    this.resetForm();
    this.editing.set(q.id);
    this.text.set(q.text);
    this.options = [...q.options];
    if (this.options.length !== 2) while (this.options.length < 4) this.options.push('');
    this.answer = q.answer;
    this.hideText = q.hideText ?? true;
    if (q.audioId) {
      this.audioId = q.audioId;
      this.http.get(`/api/v1/audio/${q.audioId}`, { responseType: 'blob' }).subscribe({
        next: b => { if (this.editing() === q.id) this.audioUrl.set(URL.createObjectURL(b)); }, error: this.fail,
      });
    }
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }
  private remove(path: string, label: string, done: () => void) {
    if (!confirm(`Hapus ${label}? Tindakan ini tidak bisa dibatalkan.`)) return;
    this.http.delete(`/api/v1/${path}`).subscribe({ next: () => { this.message.set('Dihapus.'); done(); }, error: this.fail });
  }
  removeQuestion(q: Question) {
    this.remove(`questions/${q.id}`, 'soal ini', () => { delete this.picked[q.id]; if (this.editing() === q.id) this.resetForm(); this.load('question-bank', this.questions); });
  }
  removeExam(e: Exam) { this.remove(`exams/${e.id}`, `ujian ${e.title}`, () => this.load('exams', this.exams)); }

  scheduling = signal<Exam | null>(null);
  newStart = ''; newEnd = ''; newDuration = 60;
  private local(ms: number) { return new Date(ms - new Date(ms).getTimezoneOffset() * 60000).toISOString().slice(0, 16); }
  openSchedule(e: Exam) {
    this.newStart = this.local(Date.parse(e.startAt));
    this.newEnd = this.local(Date.parse(e.endAt));
    this.newDuration = e.duration;
    this.scheduling.set(e);
  }
  saveSchedule(id: string) {
    if (!this.newStart || !this.newEnd) { this.message.set('Isi waktu mulai dan selesai.'); return; }
    const body = { startAt: new Date(this.newStart).toISOString(), endAt: new Date(this.newEnd).toISOString(), duration: this.newDuration };
    this.http.patch(`/api/v1/exams/${id}`, body).subscribe({
      next: () => { this.scheduling.set(null); this.message.set('Jadwal diubah.'); this.load('exams', this.exams); },
      error: this.fail,
    });
  }
  publish(id: string) {
    this.http.post(`/api/v1/exams/${id}/publish`, { token: this.token }).subscribe({
      next: () => { this.message.set('Ujian diterbitkan.'); this.tab.set('Daftar ujian'); this.load('exams', this.exams); },
      error: this.fail,
    });
  }
  addExam() {
    const questionIds = this.selected();
    const problem = !this.title.trim() ? 'Isi nama ujian.'
      : !questionIds.length ? 'Centang minimal satu soal.'
      : !/^[a-z0-9]{4,12}$/i.test(this.token.trim()) ? 'Isi token 4-12 huruf atau angka.'
      : !this.startAt || !this.endAt ? 'Isi waktu mulai dan selesai.' : '';
    if (problem) { this.message.set(problem); return; }
    const body = {
      title: this.title, subjectId: this.subjectId, classId: this.classId, duration: this.duration, penalty: this.penalty, passScore: this.passScore, shuffle: this.shuffle, maxViolations: this.maxViolations,
      startAt: new Date(this.startAt).toISOString(), endAt: new Date(this.endAt).toISOString(), questionIds,
    };
    this.http.post<{ id: string }>('/api/v1/exams', body).subscribe({ next: r => this.publish(r.id), error: this.fail });
  }
}
