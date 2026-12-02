import { Component, computed, inject } from '@angular/core';
import { BookingStore } from '../core/booking-store';
import { SeatState } from '../core/models';

const ROW_LABELS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';

interface SeatView {
  id: string;
  number: number;
  state: SeatState;
}
interface RowView {
  label: string;
  seats: SeatView[];
}

@Component({
  selector: 'app-seat-grid',
  template: `
    <div class="screen-label">Screen</div>
    <div class="screen-bar"></div>

    <div class="seat-grid">
      @for (row of rows(); track row.label) {
        <div class="seat-row">
          <div class="row-label">{{ row.label }}</div>
          @for (seat of row.seats; track seat.id) {
            <button
              class="seat"
              [class.seat--held-mine]="seat.state === 'mine'"
              [class.seat--held-other]="seat.state === 'other'"
              [class.seat--confirmed]="seat.state === 'confirmed'"
              [attr.aria-label]="'Seat ' + seat.id + ', ' + seat.state"
              (click)="store.holdSeat(seat.id)"
            >
              {{ seat.number }}
            </button>
          }
          <div class="row-label">{{ row.label }}</div>
        </div>
      }
    </div>

    <div class="legend">
      <div class="legend-item"><div class="legend-swatch" style="background: var(--available)"></div>Available</div>
      <div class="legend-item"><div class="legend-swatch" style="background: var(--held-mine)"></div>Your hold</div>
      <div class="legend-item"><div class="legend-swatch" style="background: var(--held-other)"></div>Other hold</div>
      <div class="legend-item"><div class="legend-swatch" style="background: var(--confirmed)"></div>Confirmed</div>
    </div>
  `,
})
export class SeatGrid {
  protected readonly store = inject(BookingStore);

  protected readonly rows = computed<RowView[]>(() => {
    const movie = this.store.selectedMovie();
    if (!movie) return [];

    const byId = new Map(this.store.seats().map((s) => [s.seat_id, s]));
    const me = this.store.userId;

    return Array.from({ length: movie.rows }, (_, r) => {
      const label = ROW_LABELS[r];
      const seats = Array.from({ length: movie.seats_per_row }, (_, i): SeatView => {
        const id = `${label}${i + 1}`;
        const info = byId.get(id);
        let state: SeatState = 'available';
        if (info?.confirmed) state = 'confirmed';
        else if (info?.booked && info.user_id === me) state = 'mine';
        else if (info?.booked) state = 'other';
        return { id, number: i + 1, state };
      });
      return { label, seats };
    });
  });
}
