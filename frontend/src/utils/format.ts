export const formatSatoshis = (sats: number): string => {
  const btc = sats / 100000000;
  return btc.toFixed(8);
};

export const formatBTC = (sats: number): string => {
  return `${formatSatoshis(sats)} BTC`;
};

export const shortenAddress = (address: string, chars = 8): string => {
  if (address.length <= chars * 2) return address;
  return `${address.slice(0, chars)}...${address.slice(-chars)}`;
};

export const copyToClipboard = async (text: string): Promise<boolean> => {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
};

