export interface TicketType {
  id: string;
  event_id: string;
  name: string;
  price: number;
  capacity: number;
  sold: number;
}

export interface TicketTypeInput {
  name: string;
  price: number;
  capacity: number;
}

export interface Event {
  id: string;
  title: string;
  description: string;
  venue: string;
  starts_at: string;
  capacity: number;
  price: number;
  ticket_types?: TicketType[];
  created_at: string;
  updated_at: string;
}

export interface EventDetail extends Event {
  available: number;
}

export interface EventListItem extends Event {
  available: number;
}

export interface EventInput {
  title: string;
  description: string;
  venue: string;
  starts_at: string;
  capacity: number;
  price: number;
  ticket_types?: TicketTypeInput[];
}

export interface EventPage {
  items: EventListItem[];
  page: number;
  limit: number;
  total: number;
}

export interface AdminEvent extends Event {
  sold: number;
}

export interface AdminEventPage {
  items: AdminEvent[];
  page: number;
  limit: number;
  total: number;
}
