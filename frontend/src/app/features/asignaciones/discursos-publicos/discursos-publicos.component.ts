import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  DiscursoPublico,
  DiscursoPublicoPayload,
  DiscursoPublicoService,
  TipoDiscurso,
} from '../../../core/services/discurso-publico.service';
import { AuthService } from '../../../core/services/auth.service';

type FiltroTipo = 'todos' | TipoDiscurso;

@Component({
  selector: 'app-discursos-publicos',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './discursos-publicos.component.html',
  styleUrls: ['./discursos-publicos.component.scss'],
})
export class DiscursosPublicosComponent implements OnInit {
  private discursoService = inject(DiscursoPublicoService);
  public authService = inject(AuthService);

  discursos = this.discursoService.discursos;
  loading = this.discursoService.loading;
  saving = signal(false);

  filtroTipo = signal<FiltroTipo>('todos');
  searchQuery = signal('');
  statusMessage = signal<{ text: string; type: 'success' | 'error' } | null>(null);

  showModal = signal(false);
  editingId = signal<string | null>(null);
  formError = signal<string | null>(null);

  form: DiscursoPublicoPayload = this.createEmptyForm();

  canCreateOrEdit = computed(
    () =>
      this.authService.isSuperAdmin() ||
      this.authService.isSuperintendente() ||
      this.authService.isAnciano()
  );

  canDelete = computed(
    () => this.authService.isSuperAdmin() || this.authService.isSuperintendente()
  );

  entrantesCount = computed(
    () => this.discursos().filter(d => d.tipo === 'entrante').length
  );

  salientesCount = computed(
    () => this.discursos().filter(d => d.tipo === 'saliente').length
  );

  listaFiltrada = computed(() => {
    const filtro = this.filtroTipo();
    const q = this.searchQuery().trim().toLowerCase();

    return [...this.discursos()]
      .filter(d => {
        if (filtro !== 'todos' && d.tipo !== filtro) return false;
        if (!q) return true;
        return (
          d.titulo.toLowerCase().includes(q) ||
          d.numero_bosquejo.toLowerCase().includes(q) ||
          d.cancion.toLowerCase().includes(q) ||
          (d.orador || '').toLowerCase().includes(q) ||
          (d.congregacion || '').toLowerCase().includes(q)
        );
      })
      .sort((a, b) => b.fecha.localeCompare(a.fecha));
  });

  ngOnInit(): void {
    this.loadDiscursos();
  }

  loadDiscursos(): void {
    this.discursoService.list().subscribe({
      error: () => this.showToast('No se pudieron cargar los discursos públicos.', 'error'),
    });
  }

  openCreateModal(defaultTipo?: TipoDiscurso): void {
    const filtro = this.filtroTipo();
    const tipoInicial: TipoDiscurso =
      defaultTipo ?? (filtro === 'saliente' ? 'saliente' : 'entrante');
    this.editingId.set(null);
    this.formError.set(null);
    this.form = this.createEmptyForm(tipoInicial);
    this.showModal.set(true);
  }

  openEditModal(item: DiscursoPublico): void {
    this.editingId.set(item.id);
    this.formError.set(null);
    this.form = {
      tipo: item.tipo,
      fecha: item.fecha,
      titulo: item.titulo,
      numero_bosquejo: item.numero_bosquejo || '',
      cancion: item.cancion || '',
      orador: item.orador || '',
      congregacion: item.congregacion || '',
      observaciones: item.observaciones || '',
    };
    this.showModal.set(true);
  }

  closeModal(): void {
    this.showModal.set(false);
    this.editingId.set(null);
    this.formError.set(null);
  }

  saveDiscurso(): void {
    const titulo = this.form.titulo.trim();
    const fecha = this.form.fecha.trim();

    if (!fecha) {
      this.formError.set('La fecha del discurso es obligatoria.');
      return;
    }
    if (!titulo) {
      this.formError.set('El título del discurso es obligatorio.');
      return;
    }

    const payload: DiscursoPublicoPayload = {
      tipo: this.form.tipo,
      fecha,
      titulo,
      numero_bosquejo: this.form.numero_bosquejo.trim(),
      cancion: this.form.cancion.trim(),
      orador: (this.form.orador || '').trim(),
      congregacion: (this.form.congregacion || '').trim(),
      observaciones: (this.form.observaciones || '').trim(),
    };

    this.saving.set(true);
    this.formError.set(null);
    const id = this.editingId();
    const request$ = id
      ? this.discursoService.update(id, payload)
      : this.discursoService.create(payload);

    request$.subscribe({
      next: () => {
        this.saving.set(false);
        this.closeModal();
        this.showToast(
          id ? 'Discurso actualizado correctamente.' : 'Discurso registrado correctamente.',
          'success'
        );
      },
      error: () => {
        this.saving.set(false);
        this.formError.set('No se pudo guardar el discurso. Verifica los datos.');
      },
    });
  }

  deleteDiscurso(item: DiscursoPublico): void {
    if (!this.canDelete()) return;
    if (!confirm(`¿Eliminar el discurso "${item.titulo}"?`)) return;

    this.discursoService.delete(item.id).subscribe({
      next: () => this.showToast('Discurso eliminado.', 'success'),
      error: () => this.showToast('No se pudo eliminar el discurso.', 'error'),
    });
  }

  formatFecha(isoDate: string): string {
    if (!isoDate) return '';
    const parts = isoDate.split('T')[0].split('-');
    if (parts.length !== 3) return isoDate;
    return `${parts[2]}/${parts[1]}/${parts[0]}`;
  }

  private createEmptyForm(tipo: TipoDiscurso = 'entrante'): DiscursoPublicoPayload {
    const today = new Date().toISOString().split('T')[0];
    return {
      tipo,
      fecha: today,
      titulo: '',
      numero_bosquejo: '',
      cancion: '',
      orador: '',
      congregacion: '',
      observaciones: '',
    };
  }

  private showToast(text: string, type: 'success' | 'error'): void {
    this.statusMessage.set({ text, type });
    setTimeout(() => {
      if (this.statusMessage()?.text === text) {
        this.statusMessage.set(null);
      }
    }, 3500);
  }
}
