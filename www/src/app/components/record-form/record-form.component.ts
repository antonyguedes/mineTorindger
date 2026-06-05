import { Component, Output, EventEmitter } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { EmissionsService, RecordConsumptionRequest } from '../../services/emissions.service';

@Component({
  selector: 'app-record-form',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './record-form.component.html',
  styleUrls: ['./record-form.component.scss']
})
export class RecordFormComponent {
  @Output() recorded = new EventEmitter<void>();

  form: FormGroup;
  loading = false;
  success = false;
  error = '';

  constructor(private fb: FormBuilder, private emissionsService: EmissionsService) {
    this.form = this.fb.group({
      id: [`REC_${Date.now()}`, Validators.required],
      machineId: ['', Validators.required],
      timestamp: [new Date().toISOString().slice(0, 16), Validators.required],
      fuelConsumedLiters: [null, [Validators.required, Validators.min(0.1)]]
    });
  }

  get estimatedCO2(): number {
    const fuel = this.form.get('fuelConsumedLiters')?.value;
    return fuel ? parseFloat((fuel * 2.68).toFixed(2)) : 0;
  }

  submit(): void {
    if (this.form.invalid) return;
    this.loading = true;
    this.error = '';
    this.success = false;

    const payload: RecordConsumptionRequest = {
      ...this.form.value,
      timestamp: new Date(this.form.value.timestamp).toISOString(),
      fuelConsumedLiters: parseFloat(this.form.value.fuelConsumedLiters)
    };

    this.emissionsService.record(payload).subscribe({
      next: () => {
        this.loading = false;
        this.success = true;
        this.recorded.emit();
        // Reset form with new ID
        this.form.patchValue({ id: `REC_${Date.now()}`, machineId: '', fuelConsumedLiters: null });
        setTimeout(() => this.success = false, 4000);
      },
      error: (err) => {
        this.loading = false;
        this.error = err?.error?.error || 'Erro ao conectar com a API. Verifique se a rede está online.';
      }
    });
  }
}
