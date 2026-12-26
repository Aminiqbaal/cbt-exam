import { Component, inject, input, OnInit, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';

interface Report {
  title: string;
  summary: { count: number; average: number; highest: number; lowest: number };
  rows: { userId: string; name: string; status: string; score?: number; violations: number }[];
  items: { text: string; correct: number; total: number }[];
}

@Component({
  selector: 'app-report',
  imports: [DecimalPipe],
  template: `
    <p role="status">{{ error() }}</p>
    @if (data(); as d) {
      <h1>Laporan: {{ d.title }}</h1>
      <div class="tiles">
        <div class="tile"><b>{{ d.summary.count }}</b><span>Peserta dinilai</span></div>
        <div class="tile"><b>{{ d.summary.average | number: '1.0-2' }}</b><span>Rata-rata</span></div>
        <div class="tile"><b>{{ d.summary.highest | number: '1.0-2' }}</b><span>Tertinggi</span></div>
        <div class="tile"><b>{{ d.summary.lowest | number: '1.0-2' }}</b><span>Terendah</span></div>
      </div>
      <h2>Nilai peserta</h2>
      <table>
        @for (r of d.rows; track r.userId) { <tr><td>{{ r.name }}</td><td>{{ r.status }}</td><td>{{ r.score }}</td><td>{{ r.violations }} pelanggaran</td></tr> }
      </table>
      <h2>Analisis butir soal</h2>
      <table>
        @for (i of d.items; track $index) { <tr><td>@if (i.text) { <div [innerHTML]="i.text"></div> } @else { (Soal audio) }</td><td>{{ i.correct }} dari {{ i.total }} benar</td></tr> }
      </table>
      <br /><button (click)="csv(d)">Unduh CSV</button> <button (click)="print()">Cetak atau simpan PDF</button>
    }`,
  styles: `:host{display:block;padding:1rem;overflow-x:auto} td{padding:.3rem .8rem} @media print{button{display:none}}`,
})
export class Report_ implements OnInit {
  id = input.required<string>();
  data = signal<Report | null>(null);
  error = signal('');
  private http = inject(HttpClient);

  ngOnInit() {
    this.http.get<Report>(`/api/v1/reports/exams/${this.id()}`).subscribe({
      next: v => this.data.set(v), error: () => this.error.set('Gagal memuat laporan.'),
    });
  }
  print() { window.print(); }
  csv(d: Report) {
    // Awalan petik mencegah isi sel dijalankan sebagai rumus Excel.
    const cell = (v: unknown) => `"${String(v ?? '').replace(/^[=+\-@]/, "'$&").replace(/"/g, '""')}"`;
    const rows = [['Nama', 'Status', 'Nilai', 'Pelanggaran'], ...d.rows.map(r => [r.name, r.status, r.score, r.violations])];
    const url = URL.createObjectURL(new Blob(['\ufeff' + rows.map(r => r.map(cell).join(',')).join('\r\n')], { type: 'text/csv' }));
    const a = Object.assign(document.createElement('a'), { href: url, download: 'laporan-nilai.csv' });
    a.click();
    URL.revokeObjectURL(url);
  }
}
