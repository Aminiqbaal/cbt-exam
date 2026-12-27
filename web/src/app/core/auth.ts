import { inject, Injectable } from '@angular/core';
import { HttpClient, HttpInterceptorFn } from '@angular/common/http';
import { CanActivateFn, Router } from '@angular/router';
import { initializeApp } from 'firebase/app';
import {
  browserSessionPersistence, EmailAuthProvider, getAuth, reauthenticateWithCredential,
  sendPasswordResetEmail, setPersistence, signInWithEmailAndPassword, signOut, updatePassword,
} from 'firebase/auth';
import { firstValueFrom, from, switchMap } from 'rxjs';
import { firebaseConfig } from '../../environment';

const fb = getAuth(initializeApp(firebaseConfig));
export type Role = 'ADM' | 'GDS' | 'STM';
export const HOME: Record<Role, string> = { ADM: '/admin', GDS: '/teacher', STM: '/student' };

async function currentRole(): Promise<Role | undefined> {
  await fb.authStateReady();
  return (await fb.currentUser?.getIdTokenResult())?.claims['role'] as Role | undefined;
}

@Injectable({ providedIn: 'root' })
export class AuthService {
  private http = inject(HttpClient);

  async login(email: string, password: string): Promise<string> {
    await setPersistence(fb, browserSessionPersistence);
    await signInWithEmailAndPassword(fb, email, password);
    const role = await currentRole();
    if (!role || !HOME[role]) {
      await signOut(fb);
      throw new Error('Akun belum memiliki role');
    }
    await firstValueFrom(this.http.post('/api/v1/auth/login', {}));
    return HOME[role];
  }

  async logout() {
    try {
      await firstValueFrom(this.http.post('/api/v1/auth/logout', {}));
    } finally {
      await signOut(fb);
    }
  }

  reset(email: string) { return sendPasswordResetEmail(fb, email); }

  async changePassword(oldPassword: string, newPassword: string) {
    const user = fb.currentUser!;
    await reauthenticateWithCredential(user, EmailAuthProvider.credential(user.email!, oldPassword));
    await updatePassword(user, newPassword);
  }
}

export const tokenInterceptor: HttpInterceptorFn = (req, next) => {
  if (!req.url.startsWith('/api/') || !fb.currentUser) return next(req);
  return from(fb.currentUser.getIdToken()).pipe(
    switchMap(t => next(req.clone({ setHeaders: { Authorization: `Bearer ${t}` } }))),
  );
};

export const roleGuard = (role: Role): CanActivateFn => async () => {
  const router = inject(Router);
  return (await currentRole()) === role || router.parseUrl('/login');
};
