import { AfterViewInit, Component, effect, ElementRef, model, OnDestroy, viewChild } from '@angular/core';

const SRC = 'https://cdn.jsdelivr.net/npm/tinymce@7.9.3/tinymce.min.js';
let loader: Promise<any> | undefined;
function load(): Promise<any> {
  return (loader ??= new Promise((resolve, reject) => {
    const s = document.createElement('script');
    s.src = SRC;
    s.onload = () => resolve((window as any).tinymce);
    s.onerror = () => { loader = undefined; reject(); };
    document.head.appendChild(s);
  }));
}

@Component({ selector: 'app-editor', template: '<textarea #area aria-label="Pertanyaan" rows="6" style="width:100%"></textarea>' })
export class Editor implements AfterViewInit, OnDestroy {
  value = model('');
  private area = viewChild.required<ElementRef<HTMLTextAreaElement>>('area');
  private editor: any;
  private destroyed = false;

  constructor() {
    // Kosongkan editor setelah soal disimpan.
    effect(() => { const v = this.value(); if (this.editor && v !== this.editor.getContent()) this.editor.setContent(v); });
  }

  async ngAfterViewInit() {
    const el = this.area().nativeElement;
    el.oninput = () => this.value.set(el.value);
    try {
      const tinymce = await load();
      if (this.destroyed) return;
      await tinymce.init({
        target: el, license_key: 'gpl', menubar: false, height: 260, branding: false, promotion: false,
        plugins: 'lists directionality',
        toolbar: 'undo redo | blocks | bold italic underline subscript superscript | bullist numlist | ltr rtl',
        // Sanitizer Angular membuang atribut style, jadi garis bawah memakai tag <u>.
        formats: { underline: { inline: 'u' } },
        paste_data_images: false,
        setup: (ed: any) => {
          this.editor = ed;
          ed.on('input change undo redo', () => this.value.set(ed.getContent()));
        },
      });
    } catch { /* CDN tidak terjangkau: textarea biasa tetap bisa dipakai */ }
  }
  ngOnDestroy() { this.destroyed = true; this.editor?.remove(); }
}
