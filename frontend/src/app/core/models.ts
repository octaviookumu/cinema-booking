export interface Movie {
  id: string;
  title: string;
  rows: number;
  seats_per_row: number;
}

export interface SeatInfo {
  seat_id: string;
  user_id: string;
  booked: boolean;
  confirmed: boolean;
}

export type SeatState = 'available' | 'mine' | 'other' | 'confirmed';

export interface HoldResponse {
  session_id: string;
  movie_id: string;
  seat_id: string;
  expires_at: string;
}

export interface ActiveSession {
  sessionId: string;
  movieId: string;
  movieTitle: string;
  seatId: string;
  expiresAt: Date;
}

export interface StatusMessage {
  text: string;
  type: 'success' | 'error';
}
