import { Component, Input, Output, EventEmitter } from '@angular/core';
import { CommonModule } from '@angular/common';
import { EmissionRecord } from '../../services/emissions.service';

@Component({
  selector: 'app-emissions-table',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './emissions-table.component.html',
  styleUrls: ['./emissions-table.component.scss']
})
export class EmissionsTableComponent {
  @Input() records: EmissionRecord[] = [];
  @Input() loading = false;

  getCO2Level(co2: number): 'low' | 'mid' | 'high' {
    if (co2 < 200) return 'low';
    if (co2 < 500) return 'mid';
    return 'high';
  }

  formatDate(iso: string): string {
    return new Date(iso).toLocaleString('pt-BR', {
      day: '2-digit', month: '2-digit', year: 'numeric',
      hour: '2-digit', minute: '2-digit'
    });
  }
}
