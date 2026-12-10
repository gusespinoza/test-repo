import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormsModule, NgForm } from '@angular/forms';
import { RouterLink, RouterOutlet } from '@angular/router';
import { finalize } from 'rxjs';

import { AuthService } from './core/auth/auth.service';
import { LoginRequest } from './core/auth/auth.models';
import { LogoComponent } from './shared/components/logo/logo.component';

interface ApiHealth {
  status: string;
  service: string;
}

@Component({
  selector: 'app-root',
  imports: [FormsModule, LogoComponent, RouterLink, RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App {
  private readonly http = inject(HttpClient);
  protected readonly auth = inject(AuthService);
  protected readonly apiStatus = signal<'loading' | 'online' | 'offline'>('loading');
  protected readonly loginOpen = signal(false);
  protected readonly loginPending = signal(false);
  protected readonly logoutPending = signal(false);
  protected readonly authMessage = signal<string | null>(null);
  protected readonly credentials: LoginRequest = { email: '', password: '' };

  constructor() {
    this.http.get<ApiHealth>('/api/health').subscribe({
      next: (health) => {
        this.apiStatus.set(health.status === 'ok' ? 'online' : 'offline');
      },
      error: () => {
        this.apiStatus.set('offline');
      }
    });
  }

  protected openLogin(): void {
    this.authMessage.set(null);
    this.loginOpen.set(true);
  }

  protected closeLogin(): void {
    if (this.loginPending()) {
      return;
    }

    this.loginOpen.set(false);
    this.authMessage.set(null);
    this.credentials.email = '';
    this.credentials.password = '';
  }

  protected signIn(form: NgForm): void {
    if (form.invalid || this.loginPending()) {
      return;
    }

    this.loginPending.set(true);
    this.authMessage.set(null);
    this.auth
      .login(this.credentials)
      .pipe(finalize(() => this.loginPending.set(false)))
      .subscribe({
        next: () => {
          this.loginOpen.set(false);
          form.resetForm();
        },
        error: (error: unknown) => {
          this.authMessage.set(
            error instanceof HttpErrorResponse && error.status === 401
              ? 'El email o la contraseña son incorrectos.'
              : 'No se pudo iniciar sesión. Inténtalo de nuevo.'
          );
        }
      });
  }

  protected signOut(): void {
    if (this.logoutPending()) {
      return;
    }

    this.logoutPending.set(true);
    this.authMessage.set(null);
    this.auth
      .logout()
      .pipe(finalize(() => this.logoutPending.set(false)))
      .subscribe({
        error: () => {
          this.authMessage.set('No se pudo cerrar sesión correctamente. La sesión local se cerró.');
          this.loginOpen.set(true);
        }
      });
  }

  protected userInitial(): string {
    return this.auth.role()?.charAt(0).toUpperCase() ?? 'U';
  }
}
