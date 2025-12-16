import { useState } from 'react';
import { useQueryClient } from 'react-query';
import { useUnusedAddress } from '../hooks/useWallet';
import { copyToClipboard } from '../utils/format';
import { walletApi } from '../services/api';

export const AddressCard = () => {
  const queryClient = useQueryClient();
  const { data: address, isLoading, error } = useUnusedAddress();
  const [copied, setCopied] = useState(false);
  const [isGenerating, setIsGenerating] = useState(false);

  const handleCopy = async () => {
    if (address?.address) {
      const success = await copyToClipboard(address.address);
      if (success) {
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
      }
    }
  };

  const handleGetNewAddress = async () => {
    setIsGenerating(true);
    try {
      // Call API to generate new address
      const newAddress = await walletApi.generateNewAddress();
      // Update cache with new address
      queryClient.setQueryData('unusedAddress', newAddress);
    } catch (err) {
      console.error('Failed to generate new address:', err);
    } finally {
      setIsGenerating(false);
    }
  };

  if (isLoading) {
    return (
      <div className="card">
        <h2>Receive Address</h2>
        <div className="loading">Loading...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card error">
        <h2>Receive Address</h2>
        <p>Failed to load address</p>
      </div>
    );
  }

  return (
    <div className="card address-card">
      <h2>📬 Receive Address</h2>
      <div className="address-content">
        <div className="address-display">
          <code className="address">{address?.address}</code>
          <button onClick={handleCopy} className="copy-btn" title="Copy to clipboard">
            {copied ? '✓' : '📋'}
          </button>
        </div>
        <div className="address-meta">
          <span>Path: {address?.derivation_path}</span>
          <span>Index: {address?.index}</span>
        </div>
        <button 
          onClick={handleGetNewAddress} 
          className="btn-secondary"
          disabled={isGenerating}
        >
          {isGenerating ? 'Generating...' : 'Get New Address'}
        </button>
      </div>
    </div>
  );
};

