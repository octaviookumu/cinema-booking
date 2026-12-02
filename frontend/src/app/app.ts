import { Component, inject } from '@angular/core';
import { BookingStore } from './core/booking-store';
import { Checkout } from './checkout/checkout';
import { MovieList } from './movie-list/movie-list';
import { SeatGrid } from './seat-grid/seat-grid';

@Component({
  selector: 'app-root',
  imports: [MovieList, SeatGrid, Checkout],
  template: `
    <header>
      <h1>Cinema Booking</h1>
      <div class="user-id">user: {{ store.userId }}</div>
    </header>

    <app-movie-list />

    @if (store.selectedMovie()) {
      <div class="content">
        <div class="screen-area">
          <app-seat-grid />
        </div>
        <div class="checkout-area">
          <app-checkout />
        </div>
      </div>
    }
  `,
})
export class App {
  protected readonly store = inject(BookingStore);

  constructor() {
    this.store.loadMovies();
  }
}
