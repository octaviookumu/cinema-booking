import { Component, computed, inject } from '@angular/core';
import { BookingStore } from '../core/booking-store';

@Component({
  selector: 'app-checkout',
  template: `
    @if (store.session(); as s) {
      <div class="checkout">
        <h3>Checkout</h3>
        <div class="checkout-info"><span>Seat:</span> {{ s.seatId }}</div>
        <div class="checkout-info"><span>Movie:</span> {{ s.movieTitle }}</div>
        <div class="checkout-info"><span>Session:</span> {{ s.sessionId.slice(0, 8) }}&hellip;</div>
        <div class="timer" [class.urgent]="store.secondsLeft() < 60">{{ time() }}</div>
        <div class="checkout-buttons">
          <button class="btn btn--confirm" (click)="store.confirm()">Confirm</button>
          <button class="btn btn--release" (click)="store.release()">Release</button>
        </div>
        @if (store.status(); as msg) {
          <div class="status-msg" [class]="msg.type">{{ msg.text }}</div>
        }
      </div>
    } @else if (store.status(); as msg) {
      <div class="checkout">
        <div class="status-msg" [class]="msg.type">{{ msg.text }}</div>
      </div>
    }
  `,
})
export class Checkout {
  protected readonly store = inject(BookingStore);

  protected readonly time = computed(() => {
    const total = this.store.secondsLeft();
    const mins = String(Math.floor(total / 60)).padStart(2, '0');
    const secs = String(total % 60).padStart(2, '0');
    return `${mins}:${secs}`;
  });
}
