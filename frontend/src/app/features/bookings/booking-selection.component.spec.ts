import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter, Router } from '@angular/router';
import { of, throwError } from 'rxjs';

import type { EventDetail } from '../events/events.models';
import { EventsService } from '../events/events.service';
import type { Order } from './bookings.models';
import { BookingSelectionComponent } from './booking-selection.component';
import { BookingsService } from './bookings.service';

describe('BookingSelectionComponent', () => {
  let fixture: ComponentFixture<BookingSelectionComponent>;
  let createBooking: jasmine.Spy;
  let getEvent: jasmine.Spy;
  let listEvents: jasmine.Spy;
  let eventID: string;
  let ticketTypeID: string;
  let available: number | undefined;
  let event: EventDetail;
  let routeSnapshot: {
    paramMap: ReturnType<typeof convertToParamMap>;
    queryParamMap: ReturnType<typeof convertToParamMap>;
  };

  beforeEach(async () => {
    eventID = '00000000-0000-0000-0000-000000000001';
    ticketTypeID = '00000000-0000-0000-0000-000000000002';
    available = 0;
    routeSnapshot = {
      paramMap: convertToParamMap({ id: eventID }),
      queryParamMap: convertToParamMap({})
    };
    event = {
      id: eventID,
      title: 'Evento agotado',
      description: '',
      venue: 'Auditorio',
      starts_at: '2026-12-01T10:00:00Z',
      capacity: 20,
      price: 0,
      ticket_types: [
        {
          id: ticketTypeID,
          event_id: eventID,
          name: 'General',
          price: 10000,
          capacity: 20,
          sold: 20
        }
      ],
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      available: 0
    };
    listEvents = jasmine.createSpy('listEvents');
    getEvent = jasmine.createSpy('getEvent').and.callFake(() => of({ ...event, available }));
    createBooking = jasmine.createSpy('createBooking');

    await TestBed.configureTestingModule({
      imports: [BookingSelectionComponent],
      providers: [
        provideRouter([]),
        {
          provide: ActivatedRoute,
          useValue: { get snapshot() { return routeSnapshot; } }
        },
        {
          provide: EventsService,
          useValue: { listEvents, getEvent }
        },
        {
          provide: BookingsService,
          useValue: { createBooking }
        }
      ]
    }).compileComponents();
  });

  function render(): HTMLElement {
    fixture = TestBed.createComponent(BookingSelectionComponent);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('loads only the event identified by the route and shows its details', () => {
    const host = render();

    expect(listEvents).not.toHaveBeenCalled();
    expect(getEvent).toHaveBeenCalledOnceWith(eventID);
    expect(host.querySelector('.event-summary h2')?.textContent?.trim()).toBe('Evento agotado');
    expect(host.querySelector('.event-summary')?.textContent).toContain('Auditorio');
    expect(host.querySelector('.event-summary')?.textContent).toContain('2026');
  });

  it('prevents creating a booking for a sold-out event', () => {
    const host = render();
    const button = host.querySelector('button[type="submit"]') as HTMLButtonElement;

    expect(button.disabled).toBeTrue();
    host.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    expect(createBooking).not.toHaveBeenCalled();
  });

  it('allows booking available tickets', () => {
    available = 5;
    const host = render();

    expect((host.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBeFalse();
  });

  it('explains when the API response is missing availability', () => {
    available = undefined;
    const host = render();

    expect(host.querySelector('[role="alert"]')?.textContent).toContain('Reinicia el backend');
    expect((host.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBeTrue();
  });

  it('shows an error and a link back to events when the event cannot be loaded', () => {
    getEvent.and.returnValue(throwError(() => new Error('not found')));
    const host = render();

    expect(host.querySelector('[role="alert"]')?.textContent).toContain('No se encontró el evento');
    expect(host.querySelector('a[routerLink="/events"]')?.textContent).toContain('Volver al listado');
  });

  it('creates a booking for the route event and navigates to its payment checkout', () => {
    available = 5;
    const order: Order = {
      id: 'booking-123',
      user_id: 'user-1',
      event_id: eventID,
      ticket_type_id: ticketTypeID,
      quantity: 3,
      status: 'pending',
      idempotency_key: 'key-1',
      expires_at: '2026-12-01T10:10:00Z',
      created_at: '2026-12-01T10:00:00Z'
    };
    createBooking.and.returnValue(of(order));
    const host = render();
    const router = TestBed.inject(Router);
    spyOn(router, 'navigate').and.returnValue(Promise.resolve(true));

    const quantity = host.querySelector('#quantity') as HTMLInputElement;
    quantity.value = '3';
    quantity.dispatchEvent(new Event('input', { bubbles: true }));
    host.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));

    expect(getEvent).toHaveBeenCalledTimes(2);
    expect(createBooking).toHaveBeenCalledOnceWith(
      jasmine.objectContaining({ event_id: eventID, quantity: 3 })
    );
    expect(router.navigate).toHaveBeenCalledOnceWith(['/bookings', order.id]);
  });

  it('displays the selected type and sends its ID with the booking', () => {
    available = 5;
    event.ticket_types![0].sold = 15;
    routeSnapshot = {
      paramMap: convertToParamMap({ ticketTypeId: ticketTypeID }),
      queryParamMap: convertToParamMap({ event_id: eventID })
    };
    const order: Order = {
      id: 'booking-456',
      user_id: 'user-1',
      event_id: eventID,
      ticket_type_id: ticketTypeID,
      quantity: 2,
      status: 'pending',
      idempotency_key: 'key-2',
      expires_at: '2026-12-01T10:10:00Z',
      created_at: '2026-12-01T10:00:00Z'
    };
    createBooking.and.returnValue(of(order));
    const host = render();
    const router = TestBed.inject(Router);
    spyOn(router, 'navigate').and.returnValue(Promise.resolve(true));

    expect(host.querySelector('.selected-ticket-type')?.textContent).toContain('General');
    expect((host.querySelector('#quantity') as HTMLInputElement).max).toBe('5');

    const quantity = host.querySelector('#quantity') as HTMLInputElement;
    quantity.value = '2';
    quantity.dispatchEvent(new Event('input', { bubbles: true }));
    host.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));

    expect(createBooking).toHaveBeenCalledOnceWith({
      ticket_type_id: ticketTypeID,
      quantity: 2,
      idempotency_key: jasmine.any(String)
    });
    expect(router.navigate).toHaveBeenCalledOnceWith(['/bookings', order.id]);
  });

  it('prevents quantities above the selected type availability', () => {
    available = 5;
    event.ticket_types![0].sold = 15;
    routeSnapshot = {
      paramMap: convertToParamMap({ ticketTypeId: ticketTypeID }),
      queryParamMap: convertToParamMap({ event_id: eventID })
    };
    const host = render();
    const quantity = host.querySelector('#quantity') as HTMLInputElement;
    quantity.value = '6';
    quantity.dispatchEvent(new Event('input', { bubbles: true }));
    fixture.detectChanges();

    expect((host.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBeTrue();
    host.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    expect(createBooking).not.toHaveBeenCalled();
  });
});
