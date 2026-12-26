import { HttpInterceptorFn, HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthService } from '../services/auth.service';

const isApiRequest = (url: string): boolean => {
  const apiOrigin = environment.apiUrl.replace(/\/api\/?$/, '');
  return (
    url.startsWith('/api') ||
    url.startsWith('/uploads/') ||
    url.startsWith(environment.apiUrl) ||
    url.startsWith(`${apiOrigin}/uploads/`)
  );
};

const isAuthEndpoint = (url: string): boolean => {
  return (
    url.includes('/auth/login') ||
    url.includes('/auth/register') ||
    url.includes('/auth/recover-request') ||
    url.includes('/auth/recover-password')
  );
};

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  const token = authService.getToken();

  if (token && isApiRequest(req.url)) {
    req = req.clone({
      setHeaders: {
        Authorization: `Bearer ${token}`
      }
    });
  }

  return next(req).pipe(
    catchError((error: HttpErrorResponse) => {
      if (error.status === 401 && !isAuthEndpoint(req.url)) {
        authService.logout();
        router.navigate(['/login']);
      }
      return throwError(() => error);
    })
  );
};
