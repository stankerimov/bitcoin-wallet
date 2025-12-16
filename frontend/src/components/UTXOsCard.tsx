import { useUTXOs } from '../hooks/useWallet';
import { formatBTC, shortenAddress } from '../utils/format';

export const UTXOsCard = () => {
  const { data, isLoading, error } = useUTXOs();

  if (isLoading) {
    return (
      <div className="card">
        <h2>UTXOs</h2>
        <div className="loading">Loading...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card error">
        <h2>UTXOs</h2>
        <p>Failed to load UTXOs</p>
      </div>
    );
  }

  return (
    <div className="card utxos-card">
      <h2>🔗 Unspent Outputs ({data?.total || 0})</h2>
      <div className="utxos-list">
        {data?.utxos && data.utxos.length > 0 ? (
          data.utxos.map((utxo) => (
            <div key={`${utxo.txid}-${utxo.vout}`} className="utxo-item">
              <div className="utxo-header">
                <span className="utxo-amount">{formatBTC(utxo.amount)}</span>
                <span className="utxo-confirmations">
                  {utxo.confirmations} conf{utxo.confirmations !== 1 ? 's' : ''}
                </span>
              </div>
              <div className="utxo-details">
                <div className="utxo-txid">
                  <span className="label">TxID:</span>
                  <code>{shortenAddress(utxo.txid, 12)}</code>
                </div>
                <div className="utxo-vout">
                  <span className="label">Vout:</span>
                  <span>{utxo.vout}</span>
                </div>
                <div className="utxo-address">
                  <span className="label">Address:</span>
                  <code>{shortenAddress(utxo.address)}</code>
                </div>
                {utxo.block_height && (
                  <div className="utxo-block">
                    <span className="label">Block:</span>
                    <span>{utxo.block_height}</span>
                  </div>
                )}
              </div>
            </div>
          ))
        ) : (
          <div className="empty-state">No UTXOs found</div>
        )}
      </div>
    </div>
  );
};

