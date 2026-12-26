import { inject } from '@angular/core';
import { ActivatedRouteSnapshot, CanActivateFn, Router } from '@angular/router';
import { AuthService } from '../services/auth.service';

export const roleGuard: CanActivateFn = (route: ActivatedRouteSnapshot) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  const allowedRoles = (route.data?.['roles'] as string[] | undefined) ?? [];
  const currentRole = authService.currentUser()?.rol;

  if (currentRole && allowedRoles.includes(currentRole)) {
    return true;
  }

  void router.navigate(['/dashboard']);
  return false;
};
