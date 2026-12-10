import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';

import { EventCardComponent } from './event-card.component';
import { FeaturedEventsCarouselComponent } from './featured-events-carousel.component';
import { EventPage } from './events.models';
import { EventsService } from './events.service';
import { LogoComponent } from '../../shared/components/logo/logo.component';

@Component({
  selector: 'app-home',
  standalone: true,
  imports: [EventCardComponent, FeaturedEventsCarouselComponent, LogoComponent, RouterLink],
  templateUrl: './home.component.html',
  styleUrl: './home.component.css'
})
export class HomeComponent {
  private readonly eventsService = inject(EventsService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly result = signal<EventPage | null>(null);
  protected readonly loading = signal(false);
  protected readonly error = signal<string | null>(null);

  constructor() {
    this.loadEvents();
  }

  protected loadEvents(): void {
    this.loading.set(true);
    this.error.set(null);
    this.result.set(null);

    this.eventsService
      .listEvents(1)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (result) => {
          this.result.set(result);
          this.loading.set(false);
        },
        error: (error: HttpErrorResponse) => {
          this.error.set(error.error?.error ?? 'No se pudieron cargar los eventos.');
          this.loading.set(false);
        }
      });
  }
}
