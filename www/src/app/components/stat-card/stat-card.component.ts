import { Component, Input } from '@angular/core';
import { NgClass, NgIf } from '@angular/common';

export type StatVariant = 'teal' | 'amber' | 'lime' | 'purple' | 'danger';

@Component({
  selector: 'app-stat-card',
  standalone: true,
  imports: [NgClass, NgIf],
  templateUrl: './stat-card.component.html',
  styleUrls: ['./stat-card.component.scss']
})
export class StatCardComponent {
  @Input() label = '';
  @Input() value = '';
  @Input() unit = '';
  @Input() sub = '';
  @Input() variant: StatVariant = 'teal';
}
