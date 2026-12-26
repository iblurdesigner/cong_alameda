import { Pipe, PipeTransform, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { AuthMediaService } from '../../core/services/auth-media.service';

@Pipe({
  name: 'authImg',
  standalone: true,
})
export class AuthImgPipe implements PipeTransform {
  private readonly authMedia = inject(AuthMediaService);

  transform(url: string | null | undefined): Observable<string> {
    return this.authMedia.getObjectUrl(url);
  }
}
