export type BookingStatus = 'pending' | 'confirmed' | 'cancelled';

export interface Order {
  id: string;
  user_id: string;
  event_id: string;
  ticket_type_id: string;
  quantity: number;
  status: BookingStatus;
  idempotency_key: string;
  expires_at: string;
  created_at: string;
}

export interface AdminBooking extends Order {
  user_email: string;
  event_title: string;
}

export interface AdminBookingPage {
  items: AdminBooking[];
  page: number;
  limit: number;
  total: number;
}

export interface BookingHistoryItem {
  id: string;
  event_title: string;
  event_starts_at: string;
  ticket_type_name: string;
  quantity: number;
  total_price: number;
  status: BookingStatus;
  created_at: string;
}

export interface BookingHistoryPage {
  items: BookingHistoryItem[];
  page: number;
  limit: number;
  total: number;
}

export type CreateBookingRequest = {
  quantity: number;
  idempotency_key: string;
} & (
  | { ticket_type_id: string; event_id?: never }
  | { event_id: string; ticket_type_id?: never }
);
