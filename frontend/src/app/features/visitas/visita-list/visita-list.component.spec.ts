import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { of } from 'rxjs';

import { VisitaListComponent } from './visita-list.component';
import { VisitaService, Visita } from '../../../core/services/visita.service';
import { UserService } from '../../../core/services/user.service';
import { AuthService } from '../../../core/services/auth.service';

describe('VisitaListComponent role behavior', () => {
  let fixture: ComponentFixture<VisitaListComponent>;
  let component: VisitaListComponent;
  let mockVisitaService: {
    loading: ReturnType<typeof signal<boolean>>;
    loadVisitas: jest.Mock;
    updateVisita: jest.Mock;
  };
  let mockUserService: { getUsers: jest.Mock };
  let mockAuth: { isVisitante: jest.Mock };

  const sampleVisita: Visita = {
    id: 'v-1',
    casa_id: 'c-1',
    fecha_programada: '2026-01-10',
    visitante_1_id: 'u-1',
    visitante_2_id: 'u-2',
    estado: 'PROGRAMADA'
  };

  const setup = (isVisitante: boolean) => {
    mockVisitaService = {
      loading: signal(false),
      loadVisitas: jest.fn().mockReturnValue(of({ data: [sampleVisita], total: 1 })),
      updateVisita: jest.fn().mockReturnValue(of(sampleVisita))
    };
    mockUserService = { getUsers: jest.fn().mockReturnValue(of([])) };
    mockAuth = { isVisitante: jest.fn().mockReturnValue(isVisitante) };

    TestBed.configureTestingModule({
      imports: [VisitaListComponent],
      providers: [
        { provide: VisitaService, useValue: mockVisitaService },
        { provide: UserService, useValue: mockUserService },
        { provide: AuthService, useValue: mockAuth }
      ]
    });

    fixture = TestBed.createComponent(VisitaListComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
    return fixture;
  };

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('does not load the user directory for VISITANTE', () => {
    setup(true);

    expect(mockVisitaService.loadVisitas).toHaveBeenCalled();
    expect(mockUserService.getUsers).not.toHaveBeenCalled();
  });

  it('loads the user directory for non-VISITANTE roles', () => {
    setup(false);

    expect(mockUserService.getUsers).toHaveBeenCalled();
  });

  it('hides visitor-assignment and edit controls for VISITANTE', () => {
    const fx = setup(true);
    component.selectedVisit.set(sampleVisita);
    fx.detectChanges();

    const text = fx.nativeElement.textContent as string;
    expect(text).not.toContain('Asignar Visitantes');
    expect(text).not.toContain('Guardar');
  });

  it('shows visitor-assignment and edit controls for non-VISITANTE roles', () => {
    const fx = setup(false);
    component.selectedVisit.set(sampleVisita);
    fx.detectChanges();

    const text = fx.nativeElement.textContent as string;
    expect(text).toContain('Asignar Visitantes');
    expect(text).toContain('Guardar');
  });
});
