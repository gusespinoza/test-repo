import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';

import { EventListItem, EventPage } from './events.models';
import { EventsService } from './events.service';
import { HomeComponent } from './home.component';

describe('HomeComponent', () => {
  let fixture: ComponentFixture<HomeComponent>;

  beforeEach(async () => {
    const items = Array.from({ length: 8 }, (_, index) =>
      createEvent(`event-${index + 1}`)
    );

    await TestBed.configureTestingModule({
      imports: [HomeComponent],
      providers: [
        provideRouter([]),
        {
          provide: EventsService,
          useValue: {
            listEvents: () => of<EventPage>({ items, page: 1, limit: 20, total: items.length })
          }
        }
      ]
    }).compileComponents();
  });

  it('shows the hero, featured carousel, categories, and only the first six upcoming events', () => {
    fixture = TestBed.createComponent(HomeComponent);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;

    expect(host.querySelector('.hero-banner h1')?.textContent?.trim()).toBe('ValpoTicket');
    expect(host.querySelector('.explore-button')?.getAttribute('href')).toBe('#upcoming-events');
    expect(host.querySelectorAll('.featured-card').length).toBe(4);
    expect(
      Array.from(host.querySelectorAll('.category-card h3')).map((heading) =>
        heading.textContent?.trim()
      )
    ).toEqual(['Música', 'Teatro', 'Cultura']);
    expect(host.querySelectorAll('#upcoming-events .event-card').length).toBe(6);
    expect(host.querySelector('#upcoming-events')?.textContent).toContain('Event event-6');
    expect(host.querySelector('#upcoming-events')?.textContent).not.toContain('Event event-7');
    expect(host.querySelector('.view-all-button')?.getAttribute('href')).toBe('/events');
  });
});

function createEvent(id: string): EventListItem {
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
    available: 100
  };
}
