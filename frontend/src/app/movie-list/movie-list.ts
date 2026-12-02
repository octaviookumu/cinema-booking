import { Component, inject } from '@angular/core';
import { BookingStore } from '../core/booking-store';

@Component({
  selector: 'app-movie-list',
  template: `
    <div class="movies">
      @for (m of store.movies(); track m.id) {
        <div
          class="movie-card"
          [class.selected]="store.selectedMovie()?.id === m.id"
          (click)="store.selectMovie(m)"
        >
          <h3>{{ m.title }}</h3>
          <p>{{ m.rows }} rows &times; {{ m.seats_per_row }} seats</p>
        </div>
      }
    </div>
  `,
})
export class MovieList {
  protected readonly store = inject(BookingStore);
}
