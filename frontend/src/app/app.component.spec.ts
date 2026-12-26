import { TestBed } from '@angular/core/testing';
import { ComponentFixture } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { AppComponent } from './app.component';
import { AuthService } from './core/services/auth.service';
import { NotificationService } from './core/services/notification.service';
import { ThemeService } from './core/services/theme.service';

describe('AppComponent menu visibility by role', () => {
  let fixture: ComponentFixture<AppComponent>;
  let mockAuth: {
    isAuthenticated: jest.Mock;
    currentUser: jest.Mock;
    isSuperAdmin: jest.Mock;
    isSuperintendente: jest.Mock;
    isAnciano: jest.Mock;
    logout: jest.Mock;
  };

  const mockNotification = {
    unreadCount: () => 0,
    loadNotifications: jest.fn()
  };

  const mockTheme = {
    isDark: () => false,
    toggle: jest.fn()
  };

  const createComponent = (rol: 'SUPER_ADMIN' | 'SUPERINTENDENTE' | 'ANCIANO' | 'VISITANTE') => {
    mockAuth = {
      isAuthenticated: jest.fn().mockReturnValue(true),
      currentUser: jest.fn().mockReturnValue({ nombre: 'Test', rol }),
      isSuperAdmin: jest.fn().mockReturnValue(rol === 'SUPER_ADMIN'),
      isSuperintendente: jest.fn().mockReturnValue(rol === 'SUPERINTENDENTE' || rol === 'SUPER_ADMIN'),
      isAnciano: jest.fn().mockReturnValue(rol === 'ANCIANO' || rol === 'SUPER_ADMIN'),
      logout: jest.fn()
    };

    TestBed.configureTestingModule({
      imports: [AppComponent],
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: mockAuth },
        { provide: NotificationService, useValue: mockNotification },
        { provide: ThemeService, useValue: mockTheme }
      ]
    });

    fixture = TestBed.createComponent(AppComponent);
    fixture.detectChanges();
    return fixture.nativeElement.textContent as string;
  };

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('shows only personal sections to VISITANTE and hides operational modules', () => {
    const text = createComponent('VISITANTE');

    expect(text).toContain('Dashboard');
    expect(text).toContain('Mi Perfil');
    expect(text).toContain('Visitas');
    expect(text).toContain('Notificaciones');
    expect(text).not.toContain('Casas');
    expect(text).not.toContain('Grupos');
    expect(text).not.toContain('Territorios');
    expect(text).not.toContain('Vida y Ministerio');
    expect(text).not.toContain('Discursos Públicos');
    expect(text).not.toContain('Publicadores');
    expect(text).not.toContain('Usuarios');
  });

  it('shows operational modules but not Usuarios to ANCIANO', () => {
    const text = createComponent('ANCIANO');

    expect(text).toContain('Casas');
    expect(text).toContain('Grupos');
    expect(text).toContain('Discursos Públicos');
    expect(text).toContain('Publicadores');
    expect(text).not.toContain('Usuarios');
  });

  it('shows Usuarios to SUPER_ADMIN', () => {
    const text = createComponent('SUPER_ADMIN');

    expect(text).toContain('Casas');
    expect(text).toContain('Publicadores');
    expect(text).toContain('Usuarios');
  });
});
