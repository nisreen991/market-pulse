import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

export interface Update {
  id: string;
  executive: string;
  role: string;
  company: string;
  ticker: string;
  exchange: 'NSE' | 'BSE';
  platform: 'LinkedIn' | 'X';
  postedAt: string;
  summary: string;
  themes: string[];
  signal: string;
  initials: string;
  color: string;
}

@Injectable({ providedIn: 'root' })
export class UpdatesService {
  private readonly http = inject(HttpClient);

  getUpdates(): Observable<Update[]> {
    return this.http.get<Update[]>('/api/updates');
  }
}
