import { CurrencyPipe, DatePipe } from '@angular/common';
import {
  AfterViewInit,
  Component,
  CUSTOM_ELEMENTS_SCHEMA,
  ElementRef,
  Input,
  ViewChild
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { register, type SwiperContainer } from 'swiper/element/bundle';

import { EventListItem } from './events.models';

register();

@Component({
  selector: 'app-featured-events-carousel',
  standalone: true,
  imports: [CurrencyPipe, DatePipe, RouterLink],
  schemas: [CUSTOM_ELEMENTS_SCHEMA],
  templateUrl: './featured-events-carousel.component.html',
  styleUrl: './featured-events-carousel.component.css'
})
export class FeaturedEventsCarouselComponent implements AfterViewInit {
  @Input({ required: true }) events!: EventListItem[];

  @ViewChild('featuredSwiper', { static: true })
  private readonly swiperElement!: ElementRef<SwiperContainer>;

  ngAfterViewInit(): void {
    const swiper = this.swiperElement.nativeElement;

    Object.assign(swiper, {
      effect: 'coverflow',
      grabCursor: true,
      centeredSlides: true,
      slidesPerView: 'auto',
      spaceBetween: 20,
      loop: this.events.length >= 4,
      navigation: true,
      pagination: { clickable: true },
      coverflowEffect: {
        rotate: 28,
        stretch: 0,
        depth: 120,
        modifier: 1,
        slideShadows: true
      }
    });

    swiper.initialize();
  }
}
