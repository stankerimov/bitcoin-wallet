import { useBalance } from '../hooks/useWallet';
import { formatBTC } from '../utils/format';

export const BalanceCard = () => {
  const { data: balance, isLoading, error } = useBalance();

  if (isLoading) {
    return (
      <div className="card">
        <h2>Balance</h2>
        <div className="loading">Loading...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card error">
        <h2>Balance</h2>
        <p>Failed to load balance</p>
      </div>
    );
  }

  return (
    <div className="card balance-card">
      <h2>💰 Wallet Balance</h2>
      <div className="balance-grid">
        <div className="balance-item">
          <div className="balance-label">Total</div>
          <div className="balance-value total">{formatBTC(balance?.total || 0)}</div>
        </div>
        <div className="balance-item">
          <div className="balance-label">Confirmed</div>
          <div className="balance-value confirmed">{formatBTC(balance?.confirmed || 0)}</div>
        </div>
        <div className="balance-item">
          <div className="balance-label">Unconfirmed</div>
          <div className="balance-value unconfirmed">{formatBTC(balance?.unconfirmed || 0)}</div>
        </div>
      </div>
    </div>
  );
};

