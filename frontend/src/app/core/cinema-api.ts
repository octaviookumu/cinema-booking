import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, catchError, map, throwError } from 'rxjs';
import { HoldResponse, Movie, SeatInfo } from './models';

/** Thin wrapper over the Go API. All paths are relative so the dev proxy / same-origin serving just works. */
@Injectable({ providedIn: 'root' })
export class CinemaApi {
  private readonly http = inject(HttpClient);

  listMovies(): Observable<Movie[]> {
    return this.http.get<Movie[]>('/movies');
  }

  listSeats(movieId: string): Observable<SeatInfo[]> {
    return this.http
      .get<SeatInfo[] | null>(`/movies/${movieId}/seats`)
      .pipe(map((seats) => seats ?? []));
  }

  holdSeat(movieId: string, seatId: string, userId: string): Observable<HoldResponse> {
    return this.http
      .post<HoldResponse | null>(`/movies/${movieId}/seats/${seatId}/hold`, { user_id: userId })
      .pipe(
        // The Go handler currently logs and returns an empty 200 on failure.
        map((res) => {
          if (!res?.session_id) throw new Error('Seat could not be held');
          return res;
        }),
        catchError((err) => throwError(() => toError(err))),
      );
  }

  confirm(sessionId: string, userId: string): Observable<void> {
    return this.http
      .put<unknown>(`/sessions/${sessionId}/confirm`, { user_id: userId })
      .pipe(
        map(() => undefined),
        catchError((err) => throwError(() => toError(err))),
      );
  }

  release(sessionId: string, userId: string): Observable<void> {
    return this.http
      .delete<void>(`/sessions/${sessionId}`, { body: { user_id: userId } })
      .pipe(catchError((err) => throwError(() => toError(err))));
  }
}

/** Go's utils.Error sends plain text; other paths may send {"error": "..."}. Handle both. */
function toError(err: unknown): Error {
  if (err instanceof HttpErrorResponse) {
    const body = err.error;
    if (typeof body === 'string' && body.trim()) return new Error(body.trim());
    if (body && typeof body === 'object' && typeof body.error === 'string') {
      return new Error(body.error);
    }
    return new Error('request failed');
  }
  return err instanceof Error ? err : new Error('request failed');
}
