import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, of } from 'rxjs';
import { map, shareReplay } from 'rxjs/operators';

@Injectable({
  providedIn: 'root',
})
export class AuthMediaService {
  private readonly http = inject(HttpClient);
  private readonly cache = new Map<string, Observable<string>>();
  private readonly objectUrls = new Set<string>();

  /**
   * Fetches a protected media URL (such as /uploads/casas/...) using the
   * authenticated HttpClient and converts it to a blob object URL.
   * Data/blob URLs pass through unchanged.
   */
  getObjectUrl(url: string | null | undefined): Observable<string> {
    if (!url) {
      return of('');
    }
    if (url.startsWith('data:') || url.startsWith('blob:')) {
      return of(url);
    }

    const cached = this.cache.get(url);
    if (cached) {
      return cached;
    }

    const req$ = this.http.get(url, { responseType: 'blob' }).pipe(
      map((blob) => {
        const objectUrl = URL.createObjectURL(blob);
        this.objectUrls.add(objectUrl);
        return objectUrl;
      }),
      shareReplay(1)
    );
    this.cache.set(url, req$);
    return req$;
  }

  /**
   * Revokes all cached blob URLs and clears the in-memory cache (call on logout).
   */
  clear(): void {
    for (const objectUrl of this.objectUrls) {
      URL.revokeObjectURL(objectUrl);
    }
    this.objectUrls.clear();
    this.cache.clear();
  }
}
