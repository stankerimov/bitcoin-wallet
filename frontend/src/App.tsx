import { QueryClient, QueryClientProvider } from 'react-query';
import { BalanceCard } from './components/BalanceCard';
import { AddressCard } from './components/AddressCard';
import { UTXOsCard } from './components/UTXOsCard';
import { HealthStatus } from './components/HealthStatus';
import './App.css';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 2,
      refetchOnWindowFocus: false,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <div className="app">
        <header className="app-header">
          <h1>₿ Bitcoin HD Wallet</h1>
          <HealthStatus />
        </header>
        <main className="app-main">
          <div className="grid">
            <BalanceCard />
            <AddressCard />
          </div>
          <UTXOsCard />
        </main>
        <footer className="app-footer">
          <p>Built with React + Go | HD Wallet (BIP44)</p>
        </footer>
      </div>
    </QueryClientProvider>
  );
}

export default App;

