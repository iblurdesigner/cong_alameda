import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../../environments/environment';
import { map } from 'rxjs/operators';

export interface User {
  id: string;
  nombre: string;
  email: string;
  rol: 'SUPER_ADMIN' | 'SUPERINTENDENTE' | 'ANCIANO' | 'VISITANTE';
  telefono?: string;
  telefono_validado: boolean;
  activo: boolean;
  estado_aprobacion?: 'PENDIENTE' | 'APROBADO' | 'RECHAZADO';
  notificaciones_email: boolean;
  notificaciones_whatsapp: boolean;
}

export interface CreateUserRequest {
  nombre: string;
  email: string;
  password: string;
  telefono?: string;
  rol?: string;
}

export interface UpdateUserRequest {
  nombre?: string;
  email?: string;
  telefono?: string;
  telefono_validado?: boolean;
  notificaciones_email?: boolean;
  notificaciones_whatsapp?: boolean;
  activo?: boolean;
  rol?: string;
}

@Injectable({ providedIn: 'root' })
export class UserService {
  constructor(private http: HttpClient) {}

  getUsers(estadoAprobacion?: string) {
    let url = `${environment.apiUrl}/users`;
    if (estadoAprobacion) {
      url += `?estado_aprobacion=${encodeURIComponent(estadoAprobacion)}`;
    }
    return this.http.get<{ data: User[] }>(url).pipe(map((res) => res.data));
  }

  approveUser(id: string, rol?: string) {
    const body = rol ? { rol } : {};
    return this.http.post<User>(`${environment.apiUrl}/users/${id}/approve`, body);
  }

  rejectUser(id: string) {
    return this.http.post<User>(`${environment.apiUrl}/users/${id}/reject`, {});
  }

  createUser(data: CreateUserRequest) {
    return this.http.post<User>(`${environment.apiUrl}/users`, data);
  }

  updateUser(id: string, data: UpdateUserRequest) {
    return this.http.put<User>(`${environment.apiUrl}/users/${id}`, data);
  }

  deleteUser(id: string) {
    return this.http.delete(`${environment.apiUrl}/users/${id}`);
  }

  getVisitantes() {
    return this.http.get<{data: User[]}>(`${environment.apiUrl}/users/visitantes`).pipe(
      map(res => res.data)
    );
  }
}
