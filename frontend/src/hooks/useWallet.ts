import { useQuery } from 'react-query';
import { walletApi } from '../services/api';

export const useBalance = () => {
  return useQuery('balance', walletApi.getBalance, {
    refetchInterval: 10000,
  });
};

export const useUnusedAddress = () => {
  return useQuery('unusedAddress', walletApi.getUnusedAddress);
};

export const useUTXOs = () => {
  return useQuery('utxos', walletApi.getUTXOs, {
    refetchInterval: 10000,
  });
};

export const useHealth = () => {
  return useQuery('health', walletApi.getHealth, {
    refetchInterval: 5000,
  });
};

