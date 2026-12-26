import { HttpClient } from '@angular/common/http';
import { greeting } from '../core/greeting';
import { Me, me } from '../core/me';
import { Component, computed, HostListener, inject, input, OnInit, signal } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../core/auth';

@Component({
  selector: 'app-shell',
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <nav>
      <strong>CBT Exam</strong><span>{{ title() }}</span>
      @for (m of menu(); track m[0]) {
        <a [routerLink]="m[0]" routerLinkActive="on" [routerLinkActiveOptions]="{ exact: true }"><i>{{ icons[m[1]] || '•' }}</i>{{ m[1] }}</a>
      }
      <button (click)="logout()">Keluar</button>
    </nav>
    <main>
      <header class="top">
        @if (deep()) { <button class="back" (click)="back()">← Kembali</button> } @else { <span>{{ title() }}</span> }
        <div class="menu">
          <button type="button" class="trigger" [attr.aria-expanded]="open()" (click)="open.set(!open())">
            <span>{{ hello }}, <strong>{{ name() }}</strong></span>
            @if (me()?.photo) { <img class="avatar" [src]="me()!.photo" alt="" /> } @else { <span class="avatar">{{ name()[0] }}</span> } ▾
          </button>
          @if (open()) {
            <div class="drop">
              <a [routerLink]="base() + '/profile'" (click)="open.set(false)">👤 Profil saya</a>
              <button type="button" (click)="logout()">🚪 Keluar</button>
            </div>
          }
        </div>
      </header><p role="status">{{ error() }}</p><router-outlet (activate)="track()" /></main>`,
  styles: `
    :host { display: grid; grid-template-columns: 14rem 1fr; min-height: 100vh; }
    nav { display: flex; flex-direction: column; gap: .25rem; padding: 1rem; background: linear-gradient(170deg, #1e1b4b, #3730a3 60%, #0f766e); position: sticky; top: 0; height: 100vh; color: #fff; }
    nav span { margin-bottom: 1rem; opacity: .8; }
    a, button { color: inherit; text-decoration: none; padding: .6rem .8rem; border-radius: 6px; background: none; border: 0; text-align: left; font: inherit; cursor: pointer; }
    a, button { transition: background .15s, transform .15s; }
    i { font-style: normal; margin-right: .6rem; }
    a:hover, button:hover { background: #ffffff1f; transform: translateX(3px); }
    .on { background: #fff; color: #312e81; font-weight: 600; }
    strong { font-size: 1.25rem; }
    main { min-width: 0; padding: 0 1.5rem 2rem; overflow-x: auto; }
    .top { display: flex; justify-content: space-between; align-items: center; gap: 1rem; flex-wrap: wrap; padding: .8rem 0; margin-bottom: .5rem; border-bottom: 1px solid var(--line); color: var(--muted); }
    .menu { position: relative; color: var(--ink); margin-left: auto; }
    .menu .trigger { display: flex; align-items: center; gap: .7rem; cursor: pointer; }
    img.avatar { object-fit: cover; }
    .drop { position: absolute; right: 0; top: 3.2rem; z-index: 20; display: grid; min-width: 12rem; background: #fff; border-radius: 12px; box-shadow: 0 12px 32px #0003; padding: .4rem; }
    main .menu button, .drop a { background: none; color: var(--ink); box-shadow: none; text-align: left; transform: none; }
    .drop a:hover, main .menu button:hover { background: #eef2ff; transform: none; box-shadow: none; }
    nav a:focus-visible, nav button:focus-visible { outline: 2px solid #fff; outline-offset: -2px; }
    @media (max-width: 700px) { :host { grid-template-columns: 1fr; } nav { flex-direction: row; flex-wrap: wrap; position: static; height: auto; } }`,
})
export class Shell implements OnInit {
  open = signal(false);
  @HostListener('document:click', ['$event']) outside(e: Event) {
    if (!(e.target as Element).closest('.menu')) this.open.set(false);
  }
  hello = greeting();
  me = me;
  name = computed(() => me()?.name || me()?.email || '…');
  deep = signal(false);
  base = () => '/' + this.router.url.split('/')[1];
  track() { this.deep.set(this.router.url.split('/').length > 2); }
  // Pantau dan Laporan kembali ke daftar ujian; halaman lain ke dashboard.
  back() {
    const page = this.router.url.split('/')[2];
    this.router.navigateByUrl(this.base() + (page === 'monitor' || page === 'report' ? '/exams' : ''));
  }
  private http = inject(HttpClient);
  ngOnInit() {
    me.set(null);
    this.http.get<Me>('/api/v1/me').subscribe({ next: u => me.set(u), error: () => {} });
  }
  icons: Record<string, string> = { Dashboard: '🏠', 'Kelola data': '🗂️', Penugasan: '🧑‍🏫', 'Kelas dan siswa': '🏫', 'Data mahasiswa': '🧑‍🎓',
    'Soal dan ujian': '📝', 'Bank soal dan ujian': '📝', 'Kerjakan ujian': '✏️', Pengumuman: '📣', Profil: '👤' };
  title = input('');
  menu = input<string[][]>([]);
  error = signal('');
  private auth = inject(AuthService);
  private router = inject(Router);
  async logout() {
    try { await this.auth.logout(); await this.router.navigateByUrl('/login'); }
    catch { this.error.set('Server tidak merespons. Sesi di perangkat ini sudah ditutup.'); }
  }
}
