import { Injectable, inject, signal } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { map, tap } from 'rxjs/operators';
import { environment } from '../../../environments/environment';

export type TipoDiscurso = 'entrante' | 'saliente';

export interface DiscursoPublico {
  id: string;
  tipo: TipoDiscurso;
  fecha: string; // YYYY-MM-DD
  titulo: string;
  numero_bosquejo: string;
  cancion: string;
  orador: string;
  congregacion: string;
  observaciones: string;
  created_at?: string;
  updated_at?: string;
}

export interface DiscursoPublicoPayload {
  tipo: TipoDiscurso;
  fecha: string;
  titulo: string;
  numero_bosquejo: string;
  cancion: string;
  orador?: string;
  congregacion?: string;
  observaciones?: string;
}

@Injectable({
  providedIn: 'root'
})
export class DiscursoPublicoService {
  private http = inject(HttpClient);
  private readonly baseUrl = `${environment.apiUrl}/discursos-publicos`;

  discursos = signal<DiscursoPublico[]>([]);
  loading = signal<boolean>(false);

  list(tipo?: TipoDiscurso | '', search?: string): Observable<DiscursoPublico[]> {
    this.loading.set(true);
    let params = new HttpParams();
    if (tipo) {
      params = params.set('tipo', tipo);
    }
    if (search && search.trim()) {
      params = params.set('search', search.trim());
    }

    return this.http.get<{ data: DiscursoPublico[] }>(this.baseUrl, { params }).pipe(
      map(res => res.data ?? []),
      tap({
        next: items => {
          this.discursos.set(items);
          this.loading.set(false);
        },
        error: () => this.loading.set(false)
      })
    );
  }

  create(payload: DiscursoPublicoPayload): Observable<DiscursoPublico> {
    return this.http.post<{ data: DiscursoPublico }>(this.baseUrl, payload).pipe(
      map(res => res.data),
      tap(created => this.discursos.update(list => [created, ...list]))
    );
  }

  update(id: string, payload: Partial<DiscursoPublicoPayload>): Observable<DiscursoPublico> {
    return this.http.put<{ data: DiscursoPublico }>(`${this.baseUrl}/${id}`, payload).pipe(
      map(res => res.data),
      tap(updated =>
        this.discursos.update(list => list.map(item => (item.id === id ? updated : item)))
      )
    );
  }

  delete(id: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/${id}`).pipe(
      tap(() => this.discursos.update(list => list.filter(item => item.id !== id)))
    );
  }
}
