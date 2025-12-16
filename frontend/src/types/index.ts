export interface Balance {
  confirmed: number;
  unconfirmed: number;
  total: number;
}

export interface UnusedAddress {
  address: string;
  derivation_path: string;
  index: number;
}

export interface UTXO {
  txid: string;
  vout: number;
  address: string;
  amount: number;
  confirmations: number;
  block_height?: number;
}

export interface UTXOResponse {
  utxos: UTXO[];
  total: number;
}

export interface HealthResponse {
  status: string;
  bitcoin: string;
  block_height: number;
}

