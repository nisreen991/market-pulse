import { Component, computed, inject, signal } from '@angular/core';
import { Update, UpdatesService } from './updates.service';

@Component({
  selector: 'app-root',
  imports: [],
  templateUrl: './app.html',
})
export class App {
  private readonly updatesService = inject(UpdatesService);
  protected readonly updates = signal<Update[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal('');
  protected readonly query = signal('');
  protected readonly selectedExchange = signal('All');
  protected readonly newestFirst = signal(true);
  protected readonly exchanges = ['All', 'NSE', 'BSE'];

  protected readonly filteredUpdates = computed(() => {
    const query = this.query().trim().toLowerCase();
    const exchange = this.selectedExchange();
    const sorted = this.updates().filter((update) => {
      const matchesExchange = exchange === 'All' || update.exchange === exchange;
      const searchable = [
        update.executive,
        update.role,
        update.company,
        update.ticker,
        update.platform,
        update.summary,
        ...update.themes,
      ]
        .join(' ')
        .toLowerCase();
      return matchesExchange && (!query || searchable.includes(query));
    });

    return sorted.sort((a, b) => {
      const order = a.postedAt.localeCompare(b.postedAt);
      return this.newestFirst() ? -order : order;
    });
  });

  protected readonly companyCount = computed(
    () => new Set(this.updates().map((update) => update.company)).size,
  );

  constructor() {
    this.reload();
  }

  protected reload(): void {
    this.loading.set(true);
    this.error.set('');
    this.updatesService.getUpdates().subscribe({
      next: (updates) => {
        this.updates.set(updates);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Check that the Go API is running, then try again.');
        this.loading.set(false);
      },
    });
  }

  protected onSearch(event: Event): void {
    this.query.set((event.target as HTMLInputElement).value);
  }

  protected selectExchange(exchange: string): void {
    this.selectedExchange.set(exchange);
  }

  protected toggleSort(): void {
    this.newestFirst.update((newestFirst) => !newestFirst);
  }

  protected clearFilters(): void {
    this.query.set('');
    this.selectedExchange.set('All');
  }

  protected exchangeCount(exchange: string): number {
    return this.updates().filter((update) => update.exchange === exchange).length;
  }

  protected platformMark(platform: string): string {
    return platform === 'LinkedIn' ? 'in' : '𝕏';
  }

  protected formatDate(value: string): string {
    return new Intl.DateTimeFormat('en-IN', {
      month: 'short',
      day: 'numeric',
      hour: 'numeric',
      minute: '2-digit',
    }).format(new Date(value));
  }
}
