import { ComponentFixture, TestBed } from '@angular/core/testing';
import { FormArray } from '@angular/forms';
import { of } from 'rxjs';

import { AdminEventsComponent } from './admin-events.component';
import { EventsService } from '../events/events.service';

describe('AdminEventsComponent', () => {
  let fixture: ComponentFixture<AdminEventsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AdminEventsComponent],
      providers: [
        {
          provide: EventsService,
          useValue: {
            listAdminEvents: () => of({ items: [], page: 1, limit: 20, total: 0 }),
            createEvent: () => of({})
          }
        }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(AdminEventsComponent);
    fixture.detectChanges();
  });

  it('creates successfully', () => {
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('initializes the ticket type FormArray with General', () => {
    const ticketTypes = fixture.componentInstance['eventForm'].controls.ticket_types;

    expect(ticketTypes instanceof FormArray).toBeTrue();
    expect(ticketTypes.length).toBe(1);
    expect(ticketTypes.at(0).getRawValue()).toEqual({
      name: 'General',
      price: 0,
      capacity: 1
    });
  });
});
