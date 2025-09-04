"use client";

import { useState, useMemo } from 'react';

interface Transaction {
  transactionId: string;
  userId: string;
  asaasId: string;
  status: string;
  type: string;
  amount: number;
  createdAt: string;
  updatedAt: string;
}

const SortIcon = ({ sortKey, sortConfig }: { sortKey: keyof Transaction, sortConfig: { key: keyof Transaction; direction: 'ascending' | 'descending' } }) => {
  const isActive = sortConfig.key === sortKey;
  if (!isActive) {
    return <div className="text-gray-400">▲▼</div>;
  }
  return <span>{sortConfig.direction === 'ascending' ? '▲' : '▼'}</span>;
};

export default function TransactionDisplay({ initialTransactions }: { initialTransactions: Transaction[] }) {
  const [transactions, setTransactions] = useState(initialTransactions);
  const [sortConfig, setSortConfig] = useState<{ key: keyof Transaction; direction: 'ascending' | 'descending' }>({
    key: 'createdAt',
    direction: 'descending',
  });

  const sortedTransactions = useMemo(() => {
    let sortableItems = [...transactions];
    if (sortConfig !== null) {
      sortableItems.sort((a, b) => {
        if (sortConfig.key === 'createdAt' || sortConfig.key === 'updatedAt') {
          const dateA = new Date(a[sortConfig.key]).getTime();
          const dateB = new Date(b[sortConfig.key]).getTime();
          if (dateA < dateB) return sortConfig.direction === 'ascending' ? -1 : 1;
          if (dateA > dateB) return sortConfig.direction === 'ascending' ? 1 : -1;
          return 0;
        }
        if (a[sortConfig.key] < b[sortConfig.key]) {
          return sortConfig.direction === 'ascending' ? -1 : 1;
        }
        if (a[sortConfig.key] > b[sortConfig.key]) {
          return sortConfig.direction === 'ascending' ? 1 : -1;
        }
        return 0;
      });
    }
    return sortableItems;
  }, [transactions, sortConfig]);

  const requestSort = (key: keyof Transaction) => {
    let direction: 'ascending' | 'descending' = 'ascending';
    if (sortConfig.key === key && sortConfig.direction === 'ascending') {
      direction = 'descending';
    }
    setSortConfig({ key, direction });
  };

  const balance = transactions.reduce((acc, tx) => {
    if (tx.status === 'CONFIRMED') {
      if (tx.type === 'CASH_IN') {
        return acc + tx.amount;
      }
      if (tx.type === 'CASH_OUT') {
        return acc - tx.amount;
      }
    }
    return acc;
  }, 0);

  const handleRefresh = async () => {
    const apiUrl = "https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/transactions";
    try {
      const res = await fetch(apiUrl, { cache: "no-store" });
      const data = await res.json();
      setTransactions(data);
    } catch (error) {
      console.error("Erro ao atualizar transações:", error);
    }
  };

  return (
    <>
      <div className="w-full max-w-sm mb-8 flex items-center gap-4">
        <div className="flex-grow bg-blue-600 text-white p-4 rounded-lg shadow-lg text-center">
          <h2 className="text-lg font-semibold text-blue-200">Saldo Confirmado</h2>
          <p className="text-3xl font-bold tracking-tight">
            R$ {balance.toFixed(2).replace('.', ',')}
          </p>
        </div>
        <button
          onClick={handleRefresh}
          className="p-2 bg-white border border-gray-200 rounded-lg shadow-lg hover:bg-gray-50"
          title="Atualizar Transações"
        >
          <span className="text-3xl">🔄</span>
        </button>
      </div>
      
      <div className="w-full max-w-6xl overflow-x-auto bg-white rounded-lg shadow-md">
        <table className="min-w-full text-left text-sm font-light">
          <thead className="border-b font-medium bg-gray-50 text-gray-800">
            <tr>
              <th scope="col" className="px-6 py-4"><button onClick={() => requestSort('status')} className="font-medium flex items-center gap-1.5">Status <SortIcon sortKey="status" sortConfig={sortConfig} /></button></th>
              <th scope="col" className="px-6 py-4"><button onClick={() => requestSort('type')} className="font-medium flex items-center gap-1.5">Tipo <SortIcon sortKey="type" sortConfig={sortConfig} /></button></th>
              <th scope="col" className="px-6 py-4"><button onClick={() => requestSort('amount')} className="font-medium flex items-center gap-1.5">Valor <SortIcon sortKey="amount" sortConfig={sortConfig} /></button></th>
              <th scope="col" className="px-6 py-4"><button onClick={() => requestSort('asaasId')} className="font-medium flex items-center gap-1.5">Asaas ID <SortIcon sortKey="asaasId" sortConfig={sortConfig} /></button></th>
              <th scope="col" className="px-6 py-4"><button onClick={() => requestSort('createdAt')} className="font-medium flex items-center gap-1.5">Data de Criação <SortIcon sortKey="createdAt" sortConfig={sortConfig} /></button></th>
            </tr>
          </thead>
          <tbody>
            {sortedTransactions.map((tx) => (
              <tr key={tx.transactionId} className="border-b hover:bg-gray-50">
                <td className="whitespace-nowrap px-6 py-4 text-gray-700"><span className={`px-2 py-1 text-xs font-semibold rounded-full ${ tx.status === 'CONFIRMED' ? 'bg-green-100 text-green-800' : tx.type === 'CASH_OUT' ? 'bg-blue-100 text-blue-800' : 'bg-yellow-100 text-yellow-800' }`}>{tx.status}</span></td>
                <td className="whitespace-nowrap px-6 py-4 text-gray-700">{tx.type}</td>
                <td className="whitespace-nowrap px-6 py-4 text-gray-700">R$ {tx.amount.toFixed(2)}</td>
                <td className="whitespace-nowrap px-6 py-4 font-mono text-xs text-gray-600">{tx.asaasId}</td>
                <td className="whitespace-nowrap px-6 py-4 text-gray-800 font-medium">{new Date(tx.createdAt).toLocaleString('pt-BR')}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {transactions.length === 0 && (
          <p className="p-6 text-center text-gray-500">Nenhuma transação encontrada.</p>
        )}
      </div>
    </>
  );
}