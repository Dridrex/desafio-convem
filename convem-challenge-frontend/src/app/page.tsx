// Ficheiro: src/app/page.tsx
import TransactionDisplay from '@/components/TransactionDisplay';

// A interface e a função getTransactions continuam aqui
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

async function getTransactions(): Promise<Transaction[]> {
  const apiUrl = "https://75vqmkeod9.execute-api.us-east-1.amazonaws.com/transactions";
  try {
    const res = await fetch(apiUrl, { cache: "no-store" });
    if (!res.ok) throw new Error('Failed to fetch data');
    return res.json();
  } catch (error) {
    console.error("Erro ao buscar transações:", error);
    return [];
  }
}

export default async function HomePage() {
  // 1. Busca os dados no servidor
  const initialTransactions = await getTransactions();

  return (
    <main className="flex min-h-screen flex-col items-center p-12 bg-gray-100">
      <h1 className="text-4xl font-bold mb-4 text-gray-800">Histórico de Transações</h1>
      {/* 2. Passa os dados para o componente de cliente */}
      <TransactionDisplay initialTransactions={initialTransactions} />
    </main>
  );
}