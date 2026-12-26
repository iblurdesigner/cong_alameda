import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService, LoginResponse } from '../../../core/services/auth.service';

type LoginAlertKind = 'error' | 'warning' | 'info';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {
  private authService = inject(AuthService);
  private router = inject(Router);

  email = '';
  password = '';
  showPassword = signal(false);
  loading = signal(false);
  error = signal<string | null>(null);
  alertKind = signal<LoginAlertKind>('error');

  goToRecovery(): void {
    void this.router.navigate(['/recovery']);
  }

  togglePasswordVisibility(): void {
    this.showPassword.update((v) => !v);
  }

  onSubmit(): void {
    if (!this.email || !this.password) {
      this.alertKind.set('error');
      this.error.set('Por favor complete todos los campos');
      return;
    }

    this.loading.set(true);
    this.error.set(null);

    this.authService.login(this.email, this.password).subscribe({
      next: (response: LoginResponse) => {
        this.authService.setAuth(response.token, response.user);
        void this.router.navigate(['/dashboard']);
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const code = err.error?.error as string | undefined;
        if (code === 'pending_approval') {
          this.alertKind.set('warning');
          this.error.set(
            err.error?.message ||
              'Tu cuenta está pendiente de aprobación por un administrador.',
          );
          return;
        }
        if (code === 'account_rejected') {
          this.alertKind.set('info');
          this.error.set(
            err.error?.message ||
              'Tu solicitud de registro fue rechazada. Contacta al superintendente si necesitas ayuda.',
          );
          return;
        }
        this.alertKind.set('error');
        this.error.set(err.error?.message || 'Credenciales inválidas');
      },
    });
  }
}