import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { EmissionsService, EmissionRecord } from '../../services/emissions.service';
import { StatCardComponent } from '../../components/stat-card/stat-card.component';
import { EmissionsTableComponent } from '../../components/emissions-table/emissions-table.component';
import { RecordFormComponent } from '../../components/record-form/record-form.component';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, StatCardComponent, EmissionsTableComponent, RecordFormComponent],
  templateUrl: './dashboard.component.html',
  styleUrls: ['./dashboard.component.scss']
})
export class DashboardComponent implements OnInit {
  records: EmissionRecord[] = [];
  loading = true;
  lastUpdated = '';

  constructor(private emissionsService: EmissionsService) {}

  ngOnInit(): void {
    this.loadRecords();
  }

  loadRecords(): void {
    this.loading = true;
    this.emissionsService.getAll().subscribe({
      next: (data) => {
        this.records = data || [];
        this.loading = false;
        this.lastUpdated = new Date().toLocaleTimeString('pt-BR');
      },
      error: () => {
        this.records = [];
        this.loading = false;
      }
    });
  }

  get totalFuel(): string {
    return this.records.reduce((acc, r) => acc + r.fuelConsumedLiters, 0).toFixed(1);
  }

  get totalCO2(): string {
    return this.records.reduce((acc, r) => acc + r.co2eEmissions, 0).toFixed(2);
  }

  get uniqueMachines(): number {
    return new Set(this.records.map(r => r.machineId)).size;
  }

  get highestEmitter(): string {
    if (!this.records.length) return '—';
    return this.records.reduce((max, r) => r.co2eEmissions > max.co2eEmissions ? r : max).machineId;
  }
}
