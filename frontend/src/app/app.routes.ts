import { Routes } from '@angular/router';
import { authGuard } from './core/guards/auth.guard';
import { roleGuard } from './core/guards/role.guard';

const OPERATIONAL_ROLES = ['SUPER_ADMIN', 'SUPERINTENDENTE', 'ANCIANO'];

export const routes: Routes = [
  {
    path: '',
    redirectTo: 'dashboard',
    pathMatch: 'full'
  },
  {
    path: 'login',
    loadComponent: () => import('./features/auth/login/login.component').then(m => m.LoginComponent)
  },
  {
    path: 'recovery',
    loadComponent: () => import('./features/auth/recovery/recovery.component').then(m => m.RecoveryComponent)
  },
  {
    path: 'registro',
    loadComponent: () => import('./features/auth/register/register.component').then(m => m.RegisterComponent)
  },
  {
    path: 'dashboard',
    loadComponent: () => import('./features/dashboard/dashboard.component').then(m => m.DashboardComponent),
    canActivate: [authGuard]
  },
  {
    path: 'perfil',
    loadComponent: () => import('./features/profile/profile.component').then(m => m.ProfileComponent),
    canActivate: [authGuard]
  },
  {
    path: 'casas',
    loadComponent: () => import('./features/casas/casa-list/casa-list.component').then(m => m.CasaListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'casas/new',
    loadComponent: () => import('./features/casas/casa-form/casa-form.component').then(m => m.CasaFormComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'casas/:id',
    loadComponent: () => import('./features/casas/casa-detail/casa-detail.component').then(m => m.CasaDetailComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'casas/:id/edit',
    loadComponent: () => import('./features/casas/casa-form/casa-form.component').then(m => m.CasaFormComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'visitas',
    loadComponent: () => import('./features/visitas/visita-list/visita-list.component').then(m => m.VisitaListComponent),
    canActivate: [authGuard]
  },
  {
    path: 'notificaciones',
    loadComponent: () => import('./features/notifications/notification-dashboard/notification-dashboard.component').then(m => m.NotificationDashboardComponent),
    canActivate: [authGuard]
  },
  // ====== FASE 2: Grupos, Territorios, Semanas ======
  {
    path: 'grupos',
    loadComponent: () => import('./features/grupos/grupo-list.component').then(m => m.GrupoListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'grupos/:id',
    loadComponent: () => import('./features/grupos/grupo-detail.component').then(m => m.GrupoDetailComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'territorios',
    loadComponent: () => import('./features/territorios/territorio-list.component').then(m => m.TerritorioListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  // ====== Día Predicación (antes Semanas) ======
  {
    path: 'dia-predicacion',
    loadComponent: () => import('./features/programa-predicacion/programa-predicacion-list.component').then(m => m.ProgramaPredicacionListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  // ====== Predicación Visita ======
  {
    path: 'predicacion-visita',
    loadComponent: () => import('./features/programa-visita/programa-visita-list.component').then(m => m.ProgramaVisitaListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  // Las siguientes rutas /semanas/:id son usadas por otros módulos (asignaciones)
  {
    path: 'semanas/:id',
    loadComponent: () => import('./features/semanas/semana-detail.component').then(m => m.SemanaDetailComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  // ====== FASE 3: Asignaciones Internas ======
  {
    path: 'asignaciones',
    loadComponent: () => import('./features/asignaciones/asignacion-list.component').then(m => m.AsignacionListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'asignaciones/semana/:id',
    loadComponent: () => import('./features/asignaciones/semana-editar.component').then(m => m.SemanaEditarComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'asignaciones/vida-y-ministerio',
    loadComponent: () => import('./features/asignaciones/vida-ministerio/vida-ministerio.component').then(m => m.VidaMinisterioComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'asignaciones/publicadores-vym',
    loadComponent: () => import('./features/asignaciones/publicadores-vym/publicadores-vym.component').then(m => m.PublicadoresVymComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'asignaciones/discursos-publicos',
    loadComponent: () => import('./features/asignaciones/discursos-publicos/discursos-publicos.component').then(m => m.DiscursosPublicosComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  // ====== Backoffice: Directorio de Publicadores y Gestión de Usuarios ======
  {
    path: 'publicadores',
    loadComponent: () => import('./features/admin/publicadores/publicadores-list.component').then(m => m.PublicadoresListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: OPERATIONAL_ROLES }
  },
  {
    path: 'usuarios',
    loadComponent: () => import('./features/admin/usuarios/usuarios-list.component').then(m => m.UsuariosListComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['SUPER_ADMIN'] }
  },
  {
    path: '**',
    redirectTo: 'dashboard'
  }
];
