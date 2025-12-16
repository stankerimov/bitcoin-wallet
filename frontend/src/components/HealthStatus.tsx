import { useHealth } from '../hooks/useWallet';

export const HealthStatus = () => {
  const { data: health, isLoading } = useHealth();

  if (isLoading) {
    return <div className="health-status loading">⏳ Checking...</div>;
  }

  const isHealthy = health?.status === 'ok' && health?.bitcoin === 'connected';

  return (
    <div className={`health-status ${isHealthy ? 'healthy' : 'unhealthy'}`}>
      <span className="status-indicator">{isHealthy ? '🟢' : '🔴'}</span>
      <span className="status-text">
        {health?.bitcoin === 'connected' ? 'Bitcoin Node Connected' : 'Bitcoin Node Disconnected'}
      </span>
      {health?.block_height && (
        <span className="block-height">Block: {health.block_height}</span>
      )}
    </div>
  );
};

