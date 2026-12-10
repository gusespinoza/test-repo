import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';

import { EventListItem, EventPage } from './events.models';
import { EventsListComponent } from './events-list.component';
import { EventsService } from './events.service';

describe('EventsListComponent cards', () => {
  let fixture: ComponentFixture<EventsListComponent>;

  beforeEach(async () => {
    const items: EventListItem[] = [
      createEvent('sold-out', 0),
      createEvent('low-stock', 49),
      createEvent('available', 50),
      createEvent('featured-four', 100),
      createEvent('not-featured', 100)
    ];

    await TestBed.configureTestingModule({
      imports: [EventsListComponent],
      providers: [
        provideRouter([]),
        {
          provide: EventsService,
          useValue: {
            listEvents: () =>
              of<EventPage>({ items, page: 1, limit: 20, total: items.length })
          }
        }
      ]
    }).compileComponents();
  });

  function render(): HTMLElement {
    fixture = TestBed.createComponent(EventsListComponent);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('shows sold-out and low-stock badges at the correct availability thresholds', () => {
    const host = render();
    const cards = host.querySelectorAll('.event-card');

    expect(cards[0].querySelector('.sold-out')?.textContent?.trim()).toBe('Agotado');
    expect(cards[1].querySelector('.low-stock')?.textContent?.trim()).toBe('Últimas entradas');
    expect(cards[2].querySelector('.availability')).toBeNull();
  });

  it('uses the event ID as the deterministic image seed', () => {
    const host = render();
    const image = host.querySelector('.event-card .event-image');

    expect(image?.getAttribute('src')).toBe('https://picsum.photos/seed/sold-out/600/400');
    expect(image?.getAttribute('loading')).toBe('lazy');
  });

  it('shows the event price in the listing and links its card to event details', () => {
    const host = render();
    const eventCard = host.querySelector('.event-card .event-image-link[href="/events/sold-out"]');

    expect(host.querySelector('.event-card .event-price')?.textContent?.replace(/\D/g, '')).toBe('12500');
    expect(eventCard).not.toBeNull();
  });

  it('shows all current-page events with Tickets actions and pagination', () => {
    const host = render();

    expect(host.querySelector('.hero-banner')).toBeNull();
    expect(host.querySelector('#events-title')?.textContent?.trim()).toBe('Cartelera completa');
    expect(host.querySelectorAll('.event-card').length).toBe(5);
    expect(host.querySelectorAll('.tickets-button').length).toBe(5);
    expect(host.querySelector('.pagination')?.textContent).toContain('Página 1 de 1');
    expect(
      Array.from(host.querySelectorAll('.tickets-button')).every(
        (button) => button.textContent?.trim() === 'Tickets'
      )
    ).toBeTrue();
    expect(host.querySelector('.tickets-button')?.getAttribute('href')).toBe('/checkout/sold-out');
  });
});

function createEvent(id: string, available: number): EventListItem {
  return {
    id,
    title: `Event ${id}`,
    description: '',
    venue: 'Auditorio',
    starts_at: '2026-12-01T10:00:00Z',
    capacity: 100,
    price: 12500,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    available
  };
}
