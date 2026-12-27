import { Component, inject, OnInit, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../core/auth';
import { Me, me } from '../core/me';

@Component({
  selector: 'app-profile',
  imports: [FormsModule],
  template: `
    <h1>Profil saya</h1>
    <p role="status">{{ message() }}</p>
    @if (me(); as u) {
      <div class="grid">
        <section class="card center">
          @if (u.photo) { <img class="avatar big" [src]="u.photo" alt="Foto profil" /> }
          @else { <div class="avatar big">{{ (u.name || u.email)[0] }}</div> }
          <h2>{{ u.name || 'Tanpa nama' }}</h2>
          <span>{{ u.email }}</span>
          <span class="badge">{{ roles[u.role] }}</span>
          <label>📷 Ganti foto <input #file type="file" accept="image/jpeg,image/png,image/webp" (change)="upload(file)" /></label>
        </section>
        @if (u.role !== 'ADM') {
          <section class="card">
            <h2>🪪 {{ u.role === 'STM' ? 'NIM' : 'NIDN/NIP' }}</h2>
            <input [(ngModel)]="number" maxlength="30" [attr.aria-label]="u.role === 'STM' ? 'NIM' : 'NIDN atau NIP'" />
            <button (click)="save({ identityNumber: number.trim() })" [disabled]="number.trim().length < 3">Simpan nomor</button>
          </section>
        }
        <section class="card">
          <h2>🔒 Ubah password</h2>
          <label class="field">Password lama <input type="password" [(ngModel)]="old" autocomplete="current-password" /></label>
          <label class="field">Password baru (minimal 8) <input type="password" [(ngModel)]="next" autocomplete="new-password" /></label>
          <label class="field">Ulangi password baru <input type="password" [(ngModel)]="again" autocomplete="new-password" /></label>
          <button (click)="password()" [disabled]="!old || next.length < 8 || next !== again">Simpan password</button>
        </section>
      </div>
    }`,
  styles: `img.avatar{object-fit:cover}`,
})
export class Profile implements OnInit {
  me = me;
  message = signal('');
  roles = { ADM: 'Administrator', GDS: 'Guru/Dosen', STM: 'Siswa/Mahasiswa' };
  number = ''; old = ''; next = ''; again = '';
  private http = inject(HttpClient);
  private auth = inject(AuthService);

  ngOnInit() {
    this.http.get<Me>('/api/v1/me').subscribe({
      next: u => { me.set(u); this.number = u.identityNumber ?? ''; },
      error: () => this.message.set('Gagal memuat profil.'),
    });
  }
  save(change: Partial<Me>) {
    this.http.put('/api/v1/me/profile', change).subscribe({
      next: () => { me.update(u => u && { ...u, ...change }); this.message.set('Profil tersimpan.'); },
      error: e => this.message.set(e.error?.error ?? 'Gagal menyimpan. Pastikan backend terbaru berjalan.'),
    });
  }
  // Foto dipotong persegi dan diperkecil ke 256 px sebelum dikirim.
  async upload(input: HTMLInputElement) {
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    try {
      const image = await createImageBitmap(file);
      const size = Math.min(image.width, image.height);
      const canvas = Object.assign(document.createElement('canvas'), { width: 256, height: 256 });
      canvas.getContext('2d')!.drawImage(image, (image.width - size) / 2, (image.height - size) / 2, size, size, 0, 0, 256, 256);
      this.save({ photo: canvas.toDataURL('image/jpeg', 0.8) });
    } catch {
      this.message.set('Berkas bukan gambar yang didukung.');
    }
  }
  async password() {
    try {
      await this.auth.changePassword(this.old, this.next);
      this.old = this.next = this.again = '';
      this.message.set('Password diubah.');
    } catch {
      this.message.set('Gagal. Periksa password lama Anda.');
    }
  }
}
