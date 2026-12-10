import { CurrencyPipe, DatePipe } from '@angular/common';
import { HttpClient, HttpErrorResponse, HttpParams } from '@angular/common/http';
import { Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';

import { BookingHistoryPage, BookingStatus } from './bookings.models';

const pageSize = 20;

@Component({
  selector: 'app-my-bookings',
  standalone: true,
  imports: [CurrencyPipe, DatePipe, RouterLink],
  templateUrl: './my-bookings.component.html',
  styleUrl: './my-bookings.component.css'
})
export class MyBookingsComponent {
  private readonly http = inject(HttpClient);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly pageResult = signal<BookingHistoryPage | null>(null);
  protected readonly pageNumber = signal(1);
  protected readonly loading = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly pageCount = computed(() => {
    const result = this.pageResult();
    return result ? Math.max(1, Math.ceil(result.total / result.limit)) : 1;
  });
  protected readonly statusLabels: Record<BookingStatus, string> = {
    pending: 'Pendiente',
    confirmed: 'Confirmada',
    cancelled: 'Cancelada'
  };

  constructor() {
    this.loadPage(1);
  }

  protected loadPage(page: number): void {
    this.pageNumber.set(page);
    this.loading.set(true);
    this.error.set(null);
    this.pageResult.set(null);
    const params = new HttpParams().set('page', page).set('limit', pageSize);

    this.http
      .get<BookingHistoryPage>('/api/my-bookings', { params })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (result) => {
          this.pageResult.set(result);
          this.pageNumber.set(result.page);
          this.loading.set(false);
        },
        error: (error: HttpErrorResponse) => {
          this.error.set(error.error?.error ?? 'No se pudieron cargar tus reservas.');
          this.loading.set(false);
        }
      });
  }

  protected previousPage(): void {
    if (this.pageNumber() > 1) {
      this.loadPage(this.pageNumber() - 1);
    }
  }

  protected nextPage(): void {
    if (this.pageNumber() < this.pageCount()) {
      this.loadPage(this.pageNumber() + 1);
    }
  }
}
