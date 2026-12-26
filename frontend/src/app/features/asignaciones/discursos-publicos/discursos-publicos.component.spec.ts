import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { DiscursosPublicosComponent } from './discursos-publicos.component';
import {
  DiscursoPublico,
  DiscursoPublicoService,
} from '../../../core/services/discurso-publico.service';
import { AuthService } from '../../../core/services/auth.service';

describe('DiscursosPublicosComponent', () => {
  let component: DiscursosPublicosComponent;
  let fixture: ComponentFixture<DiscursosPublicosComponent>;

  const sampleItems: DiscursoPublico[] = [
    {
      id: '1',
      tipo: 'entrante',
      fecha: '2026-12-27',
      titulo: 'Mantenga firme su esperanza',
      numero_bosquejo: '142',
      cancion: '45',
      orador: 'Carlos Ruiz',
      congregacion: 'Norte',
      observaciones: '',
    },
    {
      id: '2',
      tipo: 'saliente',
      fecha: '2027-01-03',
      titulo: 'La paz verdadera',
      numero_bosquejo: '18',
      cancion: '102',
      orador: 'Pedro Gómez',
      congregacion: 'Centro',
      observaciones: '',
    },
  ];

  const mockService = {
    discursos: signal<DiscursoPublico[]>(sampleItems),
    loading: signal(false),
    list: jest.fn(() => of(sampleItems)),
    create: jest.fn(),
    update: jest.fn(),
    delete: jest.fn(),
  };

  const mockAuth = {
    isSuperAdmin: jest.fn(() => false),
    isSuperintendente: jest.fn(() => true),
    isAnciano: jest.fn(() => false),
  };

  beforeEach(async () => {
    jest.clearAllMocks();
    mockService.discursos.set(sampleItems);
    mockService.loading.set(false);

    await TestBed.configureTestingModule({
      imports: [DiscursosPublicosComponent],
      providers: [
        provideRouter([]),
        { provide: DiscursoPublicoService, useValue: mockService },
        { provide: AuthService, useValue: mockAuth },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(DiscursosPublicosComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('renders fecha, titulo, numero de bosquejo and cancion for entrante and saliente talks', () => {
    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('27/12/2026');
    expect(text).toContain('Mantenga firme su esperanza');
    expect(text).toContain('#142');
    expect(text).toContain('45');
    expect(text).toContain('03/01/2027');
    expect(text).toContain('La paz verdadera');
    expect(text).toContain('#18');
    expect(text).toContain('102');
  });

  it('filters talks by tipo (entrante / saliente)', () => {
    component.filtroTipo.set('entrante');
    expect(component.listaFiltrada().length).toBe(1);
    expect(component.listaFiltrada()[0].tipo).toBe('entrante');

    component.filtroTipo.set('saliente');
    expect(component.listaFiltrada().length).toBe(1);
    expect(component.listaFiltrada()[0].tipo).toBe('saliente');
  });

  it('validates required titulo before submitting', () => {
    component.openCreateModal('entrante');
    component.form.titulo = '   ';
    component.saveDiscurso();

    expect(component.formError()).toContain('título');
    expect(mockService.create).not.toHaveBeenCalled();
  });

  it('calls create service with trimmed values when saving a new talk', () => {
    const created: DiscursoPublico = {
      id: '3',
      tipo: 'entrante',
      fecha: '2027-01-10',
      titulo: 'Nuevo discurso',
      numero_bosquejo: '99',
      cancion: '15',
      orador: '',
      congregacion: '',
      observaciones: '',
    };
    mockService.create.mockReturnValue(of(created));

    component.openCreateModal('entrante');
    component.form.fecha = '2027-01-10';
    component.form.titulo = '  Nuevo discurso  ';
    component.form.numero_bosquejo = ' 99 ';
    component.form.cancion = ' 15 ';
    component.saveDiscurso();

    expect(mockService.create).toHaveBeenCalledWith(
      expect.objectContaining({
        tipo: 'entrante',
        fecha: '2027-01-10',
        titulo: 'Nuevo discurso',
        numero_bosquejo: '99',
        cancion: '15',
      })
    );
  });
});
