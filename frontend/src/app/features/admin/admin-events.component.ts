import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import {
  FormArray,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  Validators
} from '@angular/forms';

import { AdminEventPage } from '../events/events.models';
import { EventsService } from '../events/events.service';

type TicketTypeForm = FormGroup<{
  name: FormControl<string>;
  price: FormControl<number>;
  capacity: FormControl<number>;
}>;

type EventForm = FormGroup<{
  title: FormControl<string>;
  description: FormControl<string>;
  venue: FormControl<string>;
  starts_at: FormControl<string>;
  ticket_types: FormArray<TicketTypeForm>;
}>;

function createTicketTypeForm(
  name = '',
  price = 0,
  capacity = 1
): TicketTypeForm {
  return new FormGroup({
    name: new FormControl(name, {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)]
    }),
    price: new FormControl(price, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)]
    }),
    capacity: new FormControl(capacity, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(1)]
    })
  });
}

@Component({
  selector: 'app-admin-events',
  standalone: true,
  imports: [DatePipe, ReactiveFormsModule],
  templateUrl: './admin-events.component.html',
  styleUrl: './admin.css'
})
export class AdminEventsComponent {
  private readonly eventsService = inject(EventsService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly result = signal<AdminEventPage | null>(null);
  protected readonly pageNumber = signal(1);
  protected readonly pageCount = computed(() => {
    const result = this.result();
    return result ? Math.max(1, Math.ceil(result.total / result.limit)) : 1;
  });
  protected readonly loading = signal(false);
  protected readonly submitting = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly success = signal<string | null>(null);
  protected readonly createFormVisible = signal(false);
  protected readonly eventForm: EventForm = new FormGroup({
    title: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(200)]
    }),
    description: new FormControl('', { nonNullable: true }),
    venue: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(200)]
    }),
    starts_at: new FormControl('', { nonNullable: true, validators: [Validators.required] }),
    ticket_types: new FormArray<TicketTypeForm>([createTicketTypeForm('General')])
  });

  protected get ticketTypes(): FormArray<TicketTypeForm> {
    return this.eventForm.controls.ticket_types;
  }

  constructor() {
    this.loadPage(1);
  }

  protected loadPage(page: number): void {
    this.pageNumber.set(page);
    this.loading.set(true);
    this.error.set(null);
    this.result.set(null);

    this.eventsService
      .listAdminEvents(page)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (result) => {
          this.result.set(result);
          this.pageNumber.set(result.page);
          this.loading.set(false);
        },
        error: (error: HttpErrorResponse) => {
          this.error.set(error.error?.error ?? 'No se pudieron cargar los eventos.');
          this.loading.set(false);
        }
      });
  }

  protected toggleCreateForm(): void {
    this.createFormVisible.update((visible) => !visible);
    this.error.set(null);
    this.success.set(null);
  }

  protected addTicketType(): void {
    this.ticketTypes.push(createTicketTypeForm());
  }

  protected removeTicketType(index: number): void {
    if (this.ticketTypes.length <= 1) {
      return;
    }
    this.ticketTypes.removeAt(index);
  }

  protected createEvent(): void {
    if (this.eventForm.invalid) {
      this.eventForm.markAllAsTouched();
      return;
    }

    const formValue = this.eventForm.getRawValue();
    const startsAt = new Date(formValue.starts_at);
    if (Number.isNaN(startsAt.getTime())) {
      this.error.set('Indica una fecha válida para el evento.');
      return;
    }

    const ticketTypes = formValue.ticket_types;
    if (ticketTypes.length === 0) {
      this.error.set('Agrega al menos un tipo de entrada.');
      return;
    }
    const capacity = ticketTypes.reduce((total, ticketType) => total + ticketType.capacity, 0);
    const price = Math.min(...ticketTypes.map((ticketType) => ticketType.price));

    this.submitting.set(true);
    this.error.set(null);
    this.success.set(null);
    this.eventsService
      .createEvent({
        ...formValue,
        capacity,
        price,
        ticket_types: ticketTypes,
        starts_at: startsAt.toISOString()
      })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.submitting.set(false);
          this.createFormVisible.set(false);
          this.resetCreateForm();
          this.success.set('El evento se creó correctamente.');
          this.loadPage(1);
        },
        error: (error: HttpErrorResponse) => {
          this.error.set(error.error?.error ?? 'No se pudo crear el evento.');
          this.submitting.set(false);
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

  private resetCreateForm(): void {
    this.eventForm.reset({
      title: '',
      description: '',
      venue: '',
      starts_at: ''
    });
    this.ticketTypes.clear({ emitEvent: false });
    this.ticketTypes.push(createTicketTypeForm('General'), { emitEvent: false });
  }
}
