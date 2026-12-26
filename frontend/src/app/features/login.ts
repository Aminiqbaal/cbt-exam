import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { AuthService } from '../core/auth';

@Component({
  selector: 'app-login',
  imports: [ReactiveFormsModule, MatButtonModule, MatFormFieldModule, MatInputModule],
  template: `
    <main>
      <h1>CBT Exam</h1>
      <p>Sistem Ujian Akhir Semester</p>
      <form [formGroup]="form" (ngSubmit)="submit()">
        <mat-form-field><mat-label>Email</mat-label>
          <input matInput type="email" formControlName="email" autocomplete="username" />
        </mat-form-field>
        <mat-form-field><mat-label>Password</mat-label>
          <input matInput type="password" formControlName="password" autocomplete="current-password" />
        </mat-form-field>
        <button mat-flat-button [disabled]="form.invalid || busy()">{{ busy() ? 'Memproses…' : 'Masuk' }}</button>
        <button mat-button type="button" (click)="reset()" [disabled]="form.controls.email.invalid">Reset password</button>
      </form>
      <p role="status">{{ message() }}</p>
    </main>`,
  styles: `:host{display:grid;place-items:center;min-height:100vh;padding:1rem;background:linear-gradient(140deg,#1e1b4b,#4f46e5 55%,#0f766e)} main{width:100%;max-width:25rem;background:#fff;border-radius:20px;padding:2rem;box-shadow:0 20px 60px #0004;text-align:center} h1{margin:0} form{display:grid;gap:.5rem}`,
})
export class Login {
  private auth = inject(AuthService);
  private router = inject(Router);
  busy = signal(false);
  message = signal('');
  form = inject(FormBuilder).nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', Validators.required],
  });

  async submit() {
    this.busy.set(true);
    this.message.set('');
    const { email, password } = this.form.getRawValue();
    try {
      await this.router.navigateByUrl(await this.auth.login(email, password));
    } catch {
      this.message.set('Login gagal. Periksa email, password, dan koneksi Anda.');
    } finally {
      this.busy.set(false);
    }
  }

  async reset() {
    try {
      await this.auth.reset(this.form.controls.email.value);
      this.message.set('Jika email terdaftar, tautan reset akan dikirim.');
    } catch {
      this.message.set('Tautan reset gagal dikirim. Coba lagi.');
    }
  }
}
