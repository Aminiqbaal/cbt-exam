import { signal } from '@angular/core';

export interface Me { name?: string; email: string; role: 'ADM' | 'GDS' | 'STM'; photo?: string; identityNumber?: string }

// Dipakai bersama oleh bilah atas dan halaman profil.
export const me = signal<Me | null>(null);
