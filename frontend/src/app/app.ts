import { Component, ViewEncapsulation } from '@angular/core';
import { RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet],
  template: '<router-outlet />',
  encapsulation: ViewEncapsulation.None,
  styles: `
    :root { --ink:#17232f; --muted:#5d6b79; --line:#d8e0e8; --bg:#f3f4fb; --card:#fff; --accent:#4f46e5; }
    * { box-sizing: border-box; }
    body { margin:0; background:var(--bg); color:var(--ink); font:15px/1.5 Roboto, system-ui, sans-serif; }
    h1 { font-size:1.6rem; margin:.5rem 0 1rem; } h2 { font-size:1.1rem; margin:1.5rem 0 .5rem; }
    input:not([type=radio]):not([type=checkbox]), select, textarea {
      font:inherit; color:inherit; background:var(--card); border:1px solid var(--line); border-radius:8px; padding:.55rem .75rem; min-width:12rem; max-width:100%; }
    main button, app-login button, app-student button {
      font:inherit; background:var(--accent); color:#fff; border:0; border-radius:8px; padding:.5rem 1rem; cursor:pointer; }
    button:disabled { opacity:.45; cursor:not-allowed; }
    :focus-visible { outline:3px solid #e9a23b; outline-offset:2px; }
    table { width:100%; border-collapse:collapse; background:var(--card); border:1px solid var(--line); }
    th { color:var(--muted); font-weight:600; } td, th { border-bottom:1px solid var(--line); text-align:left; padding:.6rem .8rem; }
    fieldset, .card { background:var(--card); border:1px solid var(--line); border-radius:12px; padding:1rem 1.25rem; }
    .card { display:grid; gap:.75rem; max-width:34rem; margin-bottom:1rem; } .card h2 { margin:0; }
    [role=status]:not(:empty) { background:#eef2ff; border-left:4px solid var(--accent); padding:.6rem .9rem; }
    h1 { font-weight:700; letter-spacing:-.02em; }
    table { border-radius:14px; overflow:hidden; box-shadow:0 6px 20px #312e8112; border:0; }
    th { background:#eef2ff; color:#3730a3; } tr:hover td { background:#f8f9ff; }
    fieldset, .card { box-shadow:0 6px 24px #312e8114; border:0; }
    main button { transition:transform .15s, box-shadow .15s; }
    main button:not(:disabled):hover { transform:translateY(-1px); box-shadow:0 6px 16px #4f46e555; }
    .grid { display:grid; grid-template-columns:repeat(auto-fit, minmax(19rem, 1fr)); gap:1rem; align-items:start; }
    .grid .card { max-width:none; margin:0; }
    .hero { background:linear-gradient(120deg, #4f46e5, #0f766e); color:#fff; border-radius:18px; padding:1.5rem 1.75rem; margin-bottom:1rem; }
    .q p { margin:0; }
    h1 { border-left:6px solid var(--accent); padding-left:.8rem; }
    .hero h1 { border:0; padding:0; }
    .avatar { width:2.4rem; height:2.4rem; border-radius:50%; display:grid; place-items:center; background:linear-gradient(135deg,#4f46e5,#0f766e); color:#fff; font-weight:700; text-transform:uppercase; }
    .avatar.big { width:6rem; height:6rem; font-size:2.6rem; }
    .card.center { justify-items:center; text-align:center; }
    .field { display:grid; gap:.25rem; }
    .toolbar { display:flex; flex-wrap:wrap; gap:.6rem; align-items:center; margin-bottom:1rem; }
    .tiles { display:grid; grid-template-columns:repeat(auto-fit,minmax(13rem,1fr)); gap:1rem; }
    .tile { display:grid; gap:.2rem; background:#fff; border-radius:16px; padding:1.1rem 1.25rem; box-shadow:0 6px 20px #312e8114; border-top:4px solid var(--accent); color:var(--ink); text-decoration:none; text-transform:capitalize; }
    .tile b { font-size:2.2rem; line-height:1.1; color:#3730a3; } .tile span { color:var(--muted); }
    .tile:nth-child(2) { border-top-color:#0f766e; } .tile:nth-child(3) { border-top-color:#f59e0b; } .tile:nth-child(4) { border-top-color:#db2777; }
    .tile.action { text-transform:none; transition:transform .15s, box-shadow .15s; } .tile.action i { font-size:1.8rem; font-style:normal; }
    .tile.action:hover { transform:translateY(-3px); box-shadow:0 12px 28px #312e8128; }
    .empty { text-align:center; color:var(--muted); padding:1.5rem; }
    .hero h1 { margin:0; }
    .badge { display:inline-block; background:#e0f2f1; color:#0f5f57; border-radius:99px; padding:.1rem .7rem; font-size:.85rem; font-weight:600; }
  `,
})
export class App {
  constructor() { document.title = 'CBT Exam';
    // Cegah terjemahan otomatis browser di seluruh aplikasi.
    document.documentElement.setAttribute('translate', 'no');
    document.head.appendChild(Object.assign(document.createElement('meta'), { name: 'google', content: 'notranslate' })); }
}
