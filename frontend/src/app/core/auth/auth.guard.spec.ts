import { signal, WritableSignal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router, UrlTree } from '@angular/router';

import { AuthService } from './auth.service';
import { AuthGuard } from './auth.guard';

describe('AuthGuard', () => {
  let accessToken: WritableSignal<string | null>;

  beforeEach(() => {
    accessToken = signal<string | null>(null);
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        AuthGuard,
        { provide: AuthService, useValue: { accessToken: accessToken.asReadonly() } }
      ]
    });
  });

  it('allows authenticated users', () => {
    accessToken.set('access-token');

    expect(TestBed.inject(AuthGuard).canActivate()).toBeTrue();
  });

  it('redirects users without a session to events', () => {
    const result = TestBed.inject(AuthGuard).canActivate();

    expect(result instanceof UrlTree).toBeTrue();
    if (result instanceof UrlTree) {
      expect(TestBed.inject(Router).serializeUrl(result)).toBe('/events');
    }
  });
});
