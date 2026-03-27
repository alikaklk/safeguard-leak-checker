"use client";

import { useState } from "react";

export default function Home(){
  const [email, setEmail] = useState("");
  const [result, setResult] = useState<{ email: string; found: boolean } | null>(null);

  const checkLeak = async () => {
    // go backend'ine istek atma
    const res = await fetch(`http://localhost:8080/check?email=${email}`);
    const data = await res.json();
    setResult(data);
  };

  return (
    <main className="flex flex-col items-center justify-center min-h-screen bg-gray-900 text-white p-4">
      <h1 className="text-4xl font-bold mb-8 text-blue-400">SafeGuard Leak Checker</h1>
      
      <div className="bg-gray-800 p-6 rounded-lg shadow-xl w-full max-w-md">
        <input 
          type="email" 
          placeholder="E-posta adresinizi girin..." 
          className="w-full p-3 rounded bg-gray-700 mb-4 border border-gray-600 focus:outline-none focus:border-blue-500"
          onChange={(e) => setEmail(e.target.value)}
        />
        <button 
          onClick={checkLeak}
          className="w-full bg-blue-600 hover:bg-blue-700 p-3 rounded font-bold transition"
        >
          Sızıntı Kontrol Et
        </button>

        {result && (
          <div className={`mt-6 p-4 rounded text-center font-bold ${result.found ? 'bg-red-600' : 'bg-green-600'}`}>
            {result.found ? "⚠️ DİKKAT: SIZINTI BULUNDU!" : "✅ TEBRİKLER: VERİNİZ GÜVENDE."}
          </div>
        )}
      </div>
    </main>
  );
}
