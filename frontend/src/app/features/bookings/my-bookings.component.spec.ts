import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { BookingHistoryItem, BookingHistoryPage } from './bookings.models';
import { MyBookingsComponent } from './my-bookings.component';

describe('MyBookingsComponent', () => {
  let fixture: ComponentFixture<MyBookingsComponent>;
  let httpTesting: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MyBookingsComponent],
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])]
    }).compileComponents();
    httpTesting = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpTesting.verify();
  });

  it('loads bookings and renders status, event details, price, and pending checkout link', () => {
    fixture = TestBed.createComponent(MyBookingsComponent);
    fixture.detectChanges();

    const request = httpTesting.expectOne('/api/my-bookings?page=1&limit=20');
    expect(request.request.method).toBe('GET');
    request.flush({
      items: [
        createBooking('confirmed', 'confirmed'),
        createBooking('pending', 'pending'),
        createBooking('cancelled', 'cancelled')
      ],
      page: 1,
      limit: 20,
      total: 3
    } satisfies BookingHistoryPage);
    fixture.detectChanges();

    const host = fixture.nativeElement as HTMLElement;
    const cards = host.querySelectorAll('.booking-card');
    expect(cards.length).toBe(3);
    expect(cards[0].querySelector('h2')?.textContent?.trim()).toBe('Event confirmed');
    expect(cards[0].querySelector('.event-date')?.textContent).toContain('2026');
    expect(cards[0].textContent).toContain('2x General');
    expect(cards[0].querySelector('.total-price')?.textContent?.replace(/\D/g, '')).toBe('50000');
    expect(cards[0].querySelector('.status-badge')?.textContent?.trim()).toBe('Confirmada');
    expect(cards[1].querySelector('.status-badge')?.textContent?.trim()).toBe('Pendiente');
    expect(cards[1].querySelector('.payment-button')?.getAttribute('href')).toBe('/bookings/pending');
    expect(cards[2].querySelector('.status-badge')?.textContent?.trim()).toBe('Cancelada');
    expect(cards[0].querySelector('.payment-button')).toBeNull();
    expect(cards[2].querySelector('.payment-button')).toBeNull();
  });

  it('loads the next page of history', () => {
    fixture = TestBed.createComponent(MyBookingsComponent);
    fixture.detectChanges();
    httpTesting.expectOne('/api/my-bookings?page=1&limit=20').flush({
      items: [createBooking('first-page', 'confirmed')],
      page: 1,
      limit: 20,
      total: 21
    } satisfies BookingHistoryPage);
    fixture.detectChanges();

    const nextButton = (fixture.nativeElement as HTMLElement).querySelector(
      '.pagination button:last-child'
    ) as HTMLButtonElement;
    nextButton.click();
    fixture.detectChanges();

    const nextRequest = httpTesting.expectOne('/api/my-bookings?page=2&limit=20');
    nextRequest.flush({
      items: [createBooking('second-page', 'confirmed')],
      page: 2,
      limit: 20,
      total: 21
    } satisfies BookingHistoryPage);
    fixture.detectChanges();

    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Página 2 de 2');
    expect((fixture.nativeElement as HTMLElement).querySelector('.booking-card h2')?.textContent)
      .toContain('Event second-page');
  });
});

function createBooking(id: string, status: BookingHistoryItem['status']): BookingHistoryItem {
  return {
    id,
    event_title: `Event ${id}`,
    event_starts_at: '2026-12-10T12:00:00Z',
    ticket_type_name: 'General',
    quantity: 2,
    total_price: 50000,
    status,
    created_at: '2026-12-01T12:00:00Z'
  };
}
