import { DestroyRef, Injectable, computed, inject, signal } from '@angular/core';
import { Subscription, interval } from 'rxjs';
import { CinemaApi } from './cinema-api';
import { ActiveSession, Movie, SeatInfo, StatusMessage } from './models';

const POLL_MS = 5000;

/** Central UI state (signals) for the booking flow. */
@Injectable({ providedIn: 'root' })
export class BookingStore {
  private readonly api = inject(CinemaApi);

  readonly userId = crypto.randomUUID().replace(/-/g, '').slice(0, 12);

  readonly movies = signal<Movie[]>([]);
  readonly selectedMovie = signal<Movie | null>(null);
  readonly seats = signal<SeatInfo[]>([]);
  readonly session = signal<ActiveSession | null>(null);
  readonly status = signal<StatusMessage | null>(null);
  private readonly now = signal(Date.now());

  readonly secondsLeft = computed(() => {
    const s = this.session();
    if (!s) return 0;
    return Math.max(0, Math.floor((s.expiresAt.getTime() - this.now()) / 1000));
  });

  private pollSub?: Subscription;
  private timerSub?: Subscription;
  private statusTimeout?: ReturnType<typeof setTimeout>;

  constructor() {
    inject(DestroyRef).onDestroy(() => {
      this.pollSub?.unsubscribe();
      this.timerSub?.unsubscribe();
      clearTimeout(this.statusTimeout);
    });
  }

  loadMovies(): void {
    this.api.listMovies().subscribe({
      next: (movies) => this.movies.set(movies),
      error: () => this.flash('Could not load movies', 'error'),
    });
  }

  selectMovie(movie: Movie): void {
    this.releaseActiveSession();
    this.selectedMovie.set(movie);
    this.seats.set([]);
    this.status.set(null);
    this.refreshSeats();
    this.pollSub?.unsubscribe();
    this.pollSub = interval(POLL_MS).subscribe(() => this.refreshSeats());
  }

  refreshSeats(): void {
    const movie = this.selectedMovie();
    if (!movie) return;
    this.api.listSeats(movie.id).subscribe({
      // Ignore a late response if the user already switched movies.
      next: (seats) => this.selectedMovie()?.id === movie.id && this.seats.set(seats),
      error: () => {},
    });
  }

  holdSeat(seatId: string): void {
    const movie = this.selectedMovie();
    if (!movie || this.session()) return; // one hold at a time
    this.api.holdSeat(movie.id, seatId, this.userId).subscribe({
      next: (res) => {
        this.status.set(null);
        this.session.set({
          sessionId: res.session_id,
          movieId: res.movie_id,
          movieTitle: movie.title,
          seatId: res.seat_id,
          expiresAt: new Date(res.expires_at),
        });
        this.startTimer();
        this.refreshSeats();
      },
      error: (err: Error) => {
        this.flash(err.message, 'error');
        this.refreshSeats();
      },
    });
  }

  confirm(): void {
    const s = this.session();
    if (!s) return;
    this.api.confirm(s.sessionId, this.userId).subscribe({
      next: () => {
        this.endSession();
        this.refreshSeats();
        this.flash('Confirmed!', 'success');
      },
      error: (err: Error) => this.flash(err.message, 'error', false),
    });
  }

  release(): void {
    const s = this.session();
    if (!s) return;
    this.api.release(s.sessionId, this.userId).subscribe({
      next: () => {
        this.endSession();
        this.refreshSeats();
      },
      error: (err: Error) => this.flash(err.message, 'error', false),
    });
  }

  /** Fire-and-forget release used when switching movies. */
  private releaseActiveSession(): void {
    const s = this.session();
    if (!s) return;
    this.endSession();
    this.api.release(s.sessionId, this.userId).subscribe({ error: () => {} });
  }

  private startTimer(): void {
    this.timerSub?.unsubscribe();
    this.now.set(Date.now());
    this.timerSub = interval(1000).subscribe(() => {
      this.now.set(Date.now());
      if (this.session() && this.secondsLeft() <= 0) {
        this.endSession();
        this.refreshSeats();
        this.flash('Hold expired', 'error');
      }
    });
  }

  private endSession(): void {
    this.timerSub?.unsubscribe();
    this.session.set(null);
  }

  /** Show a status message; clears itself after 3s unless `autoClear` is false and a session is active. */
  private flash(text: string, type: StatusMessage['type'], autoClear = true): void {
    clearTimeout(this.statusTimeout);
    this.status.set({ text, type });
    if (autoClear || !this.session()) {
      this.statusTimeout = setTimeout(() => {
        if (!this.session()) this.status.set(null);
      }, 3000);
    }
  }
}
