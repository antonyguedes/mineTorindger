import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface EmissionRecord {
  id: string;
  machineId: string;
  timestamp: string;
  fuelConsumedLiters: number;
  co2eEmissions: number;
  calculationMethod: string;
}

export interface RecordConsumptionRequest {
  id: string;
  machineId: string;
  timestamp: string;
  fuelConsumedLiters: number;
}

@Injectable({ providedIn: 'root' })
export class EmissionsService {
  private readonly apiUrl = 'http://localhost:8080/api/emissions';

  constructor(private http: HttpClient) {}

  getAll(): Observable<EmissionRecord[]> {
    return this.http.get<EmissionRecord[]>(`${this.apiUrl}/`);
  }

  getById(id: string): Observable<EmissionRecord> {
    return this.http.get<EmissionRecord>(`${this.apiUrl}/${id}`);
  }

  record(data: RecordConsumptionRequest): Observable<{ message: string; id: string }> {
    return this.http.post<{ message: string; id: string }>(`${this.apiUrl}/`, data);
  }
}
