import { routes } from './app.routes';

describe('app.routes role metadata', () => {
  const findRoute = (path: string) => routes.find(r => r.path === path);

  it('restricts /usuarios to SUPER_ADMIN', () => {
    expect(findRoute('usuarios')?.data?.['roles']).toEqual(['SUPER_ADMIN']);
  });

  it('restricts operational routes to SUPER_ADMIN, SUPERINTENDENTE and ANCIANO', () => {
    const operationalPaths = [
      'casas',
      'casas/new',
      'casas/:id',
      'casas/:id/edit',
      'grupos',
      'grupos/:id',
      'territorios',
      'dia-predicacion',
      'predicacion-visita',
      'semanas/:id',
      'asignaciones',
      'asignaciones/semana/:id',
      'asignaciones/vida-y-ministerio',
      'asignaciones/publicadores-vym',
      'asignaciones/discursos-publicos',
      'publicadores'
    ];

    for (const path of operationalPaths) {
      expect(findRoute(path)?.data?.['roles']).toEqual(['SUPER_ADMIN', 'SUPERINTENDENTE', 'ANCIANO']);
    }
  });

  it('keeps dashboard, perfil, visitas and notificaciones available without role restrictions', () => {
    for (const path of ['dashboard', 'perfil', 'visitas', 'notificaciones']) {
      expect(findRoute(path)?.data?.['roles']).toBeUndefined();
    }
  });
});
