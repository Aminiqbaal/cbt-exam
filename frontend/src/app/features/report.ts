import { Component, inject, input, OnInit, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';

interface Report {
  title: string;
  summary: { count: number; average: number; highest: number; lowest: number };
  passScore: number;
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
      @if (d.passScore) { <p><span class="badge">KKM {{ d.passScore }} · Lulus {{ passed(d) }} dari {{ d.summary.count }}</span></p> }
      <h2>Sebaran nilai</h2>
      <div class="card chart">
        @for (b of bands(d); track b.label) { <div><span>{{ b.label }}</span><i [style.width.%]="b.percent"></i><span>{{ b.n }}</span></div> }
      </div>
      <h2>Nilai peserta</h2>
      <table>
        @for (r of d.rows; track r.userId) { <tr><td>{{ r.name }}</td><td>{{ r.status }}</td><td>{{ r.score }}</td><td>{{ r.violations }} pelanggaran</td></tr> }
      </table>
      <h2>Analisis butir soal</h2>
      <table>
        @for (i of d.items; track $index) { <tr><td>@if (i.text) { <div [innerHTML]="i.text"></div> } @else { (Soal audio) }</td><td>{{ i.correct }} dari {{ i.total }} benar<div class="bar"><i [style.width.%]="i.total ? (i.correct * 100) / i.total : 0"></i></div></td></tr> }
      </table>
      <br /><button (click)="csv(d)">Unduh CSV</button> <button (click)="excel(d)">Unduh Excel</button> <button (click)="print()">Cetak atau simpan PDF</button>
    }`,
  styles: `:host{display:block;padding:1rem;overflow-x:auto} td{padding:.3rem .8rem} .chart{max-width:none} .chart div{display:grid;grid-template-columns:5rem 1fr 2rem;gap:.6rem;align-items:center} i{display:block;height:.8rem;border-radius:4px;background:linear-gradient(90deg,#4f46e5,#0f766e)} .bar{min-width:10rem;background:#eef2ff;border-radius:4px} @media print{button{display:none}}`,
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
  private scores(d: Report) { return d.rows.map(r => r.score).filter((s): s is number => typeof s === 'number'); }
  passed(d: Report) { return this.scores(d).filter(s => s >= d.passScore).length; }
  bands(d: Report) {
    const all = this.scores(d);
    return ['0-20', '21-40', '41-60', '61-80', '81-100'].map((label, i) => {
      const n = all.filter(s => Math.min(4, Math.max(0, Math.ceil(s / 20) - 1)) === i).length;
      return { label, n, percent: all.length ? (n * 100) / all.length : 0 };
    });
  }
  async excel(d: Report) {
    try {
      const w = window as any;
      if (!w.ExcelJS) await new Promise((ok, no) => document.head.appendChild(Object.assign(document.createElement('script'),
        { src: 'https://cdn.jsdelivr.net/npm/exceljs@4.4.0/dist/exceljs.min.js', onload: ok, onerror: no })));
      const book = new w.ExcelJS.Workbook();
      const sheet = book.addWorksheet('Nilai');
      sheet.columns = [{ header: 'Nama', width: 32 }, { header: 'Status', width: 18 }, { header: 'Nilai', width: 10 }, { header: 'Pelanggaran', width: 14 }, { header: 'Kelulusan', width: 14 }];
      for (const r of d.rows) sheet.addRow([r.name, r.status, r.score, r.violations, d.passScore && r.score !== undefined ? (r.score >= d.passScore ? 'Lulus' : 'Tidak lulus') : '']);
      sheet.getRow(1).font = { bold: true };
      const url = URL.createObjectURL(new Blob([await book.xlsx.writeBuffer()]));
      Object.assign(document.createElement('a'), { href: url, download: 'laporan-nilai.xlsx' }).click();
      URL.revokeObjectURL(url);
    } catch {
      this.error.set('Gagal membuat Excel. Periksa koneksi internet.');
    }
  }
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
