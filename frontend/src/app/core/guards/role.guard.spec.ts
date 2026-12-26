import { TestBed } from '@angular/core/testing';
import { ActivatedRouteSnapshot, Router } from '@angular/router';

import { roleGuard } from './role.guard';
import { AuthService, User } from '../services/auth.service';

describe('roleGuard', () => {
  const baseUser: User = {
    id: 'u-1',
    nombre: 'Test User',
    email: 'test@example.com',
    telefono_validado: true,
    rol: 'ANCIANO',
    activo: true,
    notificaciones_email: true,
    notificaciones_whatsapp: false
  };

  let currentUser: User | null;
  let authService: { currentUser: jest.Mock };
  let router: { navigate: jest.Mock };

  const runGuard = (roles: string[]) => {
    const route = { data: { roles } } as unknown as ActivatedRouteSnapshot;
    return TestBed.runInInjectionContext(() => roleGuard(route, {} as never));
  };

  beforeEach(() => {
    currentUser = null;
    authService = { currentUser: jest.fn(() => currentUser) };
    router = { navigate: jest.fn() };

    TestBed.configureTestingModule({
      providers: [
        { provide: AuthService, useValue: authService },
        { provide: Router, useValue: router }
      ]
    });
  });

  it('allows a user whose role is in the allowed list', () => {
    currentUser = { ...baseUser, rol: 'ANCIANO' };

    const result = runGuard(['SUPER_ADMIN', 'SUPERINTENDENTE', 'ANCIANO']);

    expect(result).toBe(true);
    expect(router.navigate).not.toHaveBeenCalled();
  });

  it('rejects VISITANTE on operational routes and redirects to dashboard', () => {
    currentUser = { ...baseUser, rol: 'VISITANTE' };

    const result = runGuard(['SUPER_ADMIN', 'SUPERINTENDENTE', 'ANCIANO']);

    expect(result).toBe(false);
    expect(router.navigate).toHaveBeenCalledWith(['/dashboard']);
  });

  it('rejects when there is no authenticated user', () => {
    currentUser = null;

    const result = runGuard(['SUPER_ADMIN']);

    expect(result).toBe(false);
    expect(router.navigate).toHaveBeenCalledWith(['/dashboard']);
  });

  it('rejects when route has no roles configured', () => {
    currentUser = { ...baseUser, rol: 'SUPER_ADMIN' };

    const result = runGuard([]);

    expect(result).toBe(false);
    expect(router.navigate).toHaveBeenCalledWith(['/dashboard']);
  });

  it('allows SUPER_ADMIN on admin-only routes', () => {
    currentUser = { ...baseUser, rol: 'SUPER_ADMIN' };

    const result = runGuard(['SUPER_ADMIN']);

    expect(result).toBe(true);
  });
});
