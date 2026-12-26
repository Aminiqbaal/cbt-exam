import { ApplicationConfig } from '@angular/core';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { provideRouter, Route, Routes, withComponentInputBinding } from '@angular/router';
import { Role, roleGuard, tokenInterceptor } from './core/auth';
import { Assign } from './features/assign';
import { Dashboard } from './features/dashboard';
import { Profile } from './features/profile';
import { Exams } from './features/exams';
import { Info } from './features/info';
import { Login } from './features/login';
import { Manage } from './features/manage';
import { Monitor } from './features/monitor';
import { Report_ } from './features/report';
import { Shell } from './features/shell';
import { Student } from './features/student';
import { Students } from './features/students';

const common: Routes = [
  { path: '', component: Dashboard },
  { path: 'info', component: Info },
  { path: 'profile', component: Profile },
];
const teaching: Routes = [
  { path: 'exams', component: Exams },
  { path: 'monitor/:id', component: Monitor },
  { path: 'report/:id', component: Report_ },
];
const area = (path: string, role: Role, title: string, menu: string[][], children: Routes): Route => ({
  path, component: Shell, canActivate: [roleGuard(role)],
  data: { title, menu: [[`/${path}`, 'Dashboard'], ...menu, [`/${path}/info`, 'Pengumuman'], [`/${path}/profile`, 'Profil']] },
  children: [...common, ...children],
});

const routes: Routes = [
  { path: 'login', component: Login },
  // Halaman ujian sengaja tanpa menu samping.
  { path: 'student/exams', component: Student, canActivate: [roleGuard('STM')] },
  area('admin', 'ADM', 'Administrator', [['/admin/data', 'Kelola data'], ['/admin/assign', 'Penugasan'], ['/admin/exams', 'Soal dan ujian']],
    [...teaching, { path: 'data', component: Manage }, { path: 'assign', component: Assign }]),
  area('teacher', 'GDS', 'Guru/Dosen', [['/teacher/students', 'Data mahasiswa'], ['/teacher/assign', 'Kelas dan siswa'], ['/teacher/exams', 'Bank soal dan ujian']], [...teaching, { path: 'assign', component: Assign }, { path: 'students', component: Students }]),
  area('student', 'STM', 'Siswa/Mahasiswa', [['/student/exams', 'Kerjakan ujian']], []),
  { path: '**', redirectTo: 'login' },
];

export const appConfig: ApplicationConfig = {
  providers: [
    provideRouter(routes, withComponentInputBinding()),
    provideHttpClient(withInterceptors([tokenInterceptor])),
  ],
};
