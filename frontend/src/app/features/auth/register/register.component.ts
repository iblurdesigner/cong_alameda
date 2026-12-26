import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService } from '../../../core/services/auth.service';

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './register.component.html',
  styleUrl: './register.component.scss',
})
export class RegisterComponent {
  private authService = inject(AuthService);

  nombre = '';
  email = '';
  telefono = '';
  password = '';
  confirmPassword = '';
  showPassword = signal(false);
  loading = signal(false);
  error = signal<string | null>(null);
  submitted = signal(false);

  togglePasswordVisibility(): void {
    this.showPassword.update((v) => !v);
  }

  passwordsMatch(): boolean {
    return !this.password || !this.confirmPassword || this.password === this.confirmPassword;
  }

  onSubmit(): void {
    if (!this.nombre || !this.email || !this.password) {
      this.error.set('Completa nombre, correo y contraseña');
      return;
    }
    if (this.password.length < 8) {
      this.error.set('La contraseña debe tener al menos 8 caracteres');
      return;
    }
    if (!this.passwordsMatch()) {
      this.error.set('Las contraseñas no coinciden');
      return;
    }

    this.loading.set(true);
    this.error.set(null);

    this.authService
      .register({
        nombre: this.nombre.trim(),
        email: this.email.trim(),
        password: this.password,
        telefono: this.telefono.trim() || undefined,
      })
      .subscribe({
        next: () => {
          this.loading.set(false);
          this.submitted.set(true);
        },
        error: (err: HttpErrorResponse) => {
          this.loading.set(false);
          this.error.set(err.error?.message || 'No se pudo completar el registro');
        },
      });
  }
}