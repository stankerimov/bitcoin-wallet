import axios from 'axios';
import type { Balance, UnusedAddress, UTXOResponse, HealthResponse } from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
});

export const walletApi = {
  getBalance: async (): Promise<Balance> => {
    const { data } = await api.get<Balance>('/balance');
    return data;
  },

  getUnusedAddress: async (): Promise<UnusedAddress> => {
    const { data } = await api.get<UnusedAddress>('/address/unused');
    return data;
  },

  generateNewAddress: async (): Promise<UnusedAddress> => {
    const { data } = await api.post<UnusedAddress>('/address/new');
    return data;
  },

  getUTXOs: async (): Promise<UTXOResponse> => {
    const { data } = await api.get<UTXOResponse>('/utxos');
    return data;
  },

  getHealth: async (): Promise<HealthResponse> => {
    const { data } = await api.get<HealthResponse>('/health');
    return data;
  },
};

