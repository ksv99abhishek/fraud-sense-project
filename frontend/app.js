// State variables
let transactionCount = 1;
// Genuine Datasets pulled directly from ml/creditcard.csv
const REAL_FRAUD_FEATURES = [
    -2.31222654, 1.95199201, -1.60985073, 3.99790559, -0.52218786, -1.42654532, 
    -2.53738731, 1.39165725, -2.77008928, -2.77227214, 3.20203321, -2.89990739, 
    -0.59522188, -4.28925378, 0.38972412, -1.14074718, -2.83005567, -0.01682247, 
    0.41695571, 0.12691056, 0.51723237, -0.03504937, -0.46521108, 0.32019820, 
    0.04451917, 0.17783980, 0.26114500, -0.14327587
];

const REAL_LEGIT_FEATURES = [
    -1.35980713, -0.07278117, 2.53634674, 1.37815522, -0.33832077, 0.46238778, 
    0.23959855, 0.09869790, 0.36378697, 0.09079417, -0.55159953, -0.61780086, 
    -0.99138985, -0.31116935, 1.46817697, -0.47040053, 0.20797124, 0.02579058, 
    0.40399296, 0.25141210, -0.01830678, 0.27783758, -0.11047391, 0.06692807, 
    0.12853936, -0.18911484, 0.13355838, -0.02105305
];
let currentFeatures = [];

// DOM Elements
const form = document.getElementById('scan-form');
const txnIdInput = document.getElementById('txn-id');
const amountInput = document.getElementById('amount');
const merchantInput = document.getElementById('merchant');
const overlay = document.getElementById('scanning-overlay');

const resultCard = document.getElementById('latest-result');
const resultStatusTitle = document.getElementById('result-status-title');
const resultScore = document.getElementById('result-score');
const resultMessage = document.getElementById('result-message');
const riskBar = document.getElementById('risk-bar');

const latencyMetric = document.getElementById('latency-metric');

const batchBtn = document.getElementById('btn-batch-upload');
const csvInput = document.getElementById('csv-upload');
const fraudLog = document.getElementById('fraud-log');
const legitLog = document.getElementById('legit-log');
const fraudCountLabel = document.getElementById('fraud-count');
const legitCountLabel = document.getElementById('legit-count');

function getNextTxnId() {
    transactionCount++;
    return `TXN-DEMO-${String(transactionCount).padStart(3, '0')}`;
}

function fillLegitimate() {
    amountInput.value = "149.62"; 
    const merchants = ["Starbucks", "Amazon Prime", "Uber Eats", "Netflix"];
    merchantInput.value = merchants[Math.floor(Math.random() * merchants.length)];
    currentFeatures = REAL_LEGIT_FEATURES;
}

function fillFraud() {
    amountInput.value = "149.62"; // Identical amount but wildly different mathematical PCAs!
    const merchants = ["Offshore Wire Transfer", "DarkWeb Crypto Exchange", "Unknown Merchant"];
    merchantInput.value = merchants[Math.floor(Math.random() * merchants.length)];
    currentFeatures = REAL_FRAUD_FEATURES;
}

const formatter = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' });

// Single Scan
form.addEventListener('submit', async (e) => {
    e.preventDefault();
    if(e.submitter && e.submitter.id === 'btn-batch-upload') return; // Don't trigger on batch button

    const requestData = {
        transaction_id: txnIdInput.value,
        amount: parseFloat(amountInput.value),
        merchant: merchantInput.value,
        card_last4: "9999"
    };
    if (currentFeatures.length > 0) requestData.features = currentFeatures;

    overlay.classList.remove('hidden');
    resultCard.classList.add('hidden');
    await new Promise(r => setTimeout(r, 800));

    const startTime = performance.now();
    try {
        const response = await fetch('/verify', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(requestData)
        });
        if (!response.ok) throw new Error("API Connection Failed");
        const data = await response.json();
        
        latencyMetric.innerText = `${Math.round(performance.now() - startTime)}ms`;
        displayResult(data);
        addToLiveFeed(data, requestData);
        resultCard.classList.remove('hidden');
    } catch (err) {
        console.error(err);
        alert(err.message);
    } finally {
        overlay.classList.add('hidden');
        txnIdInput.value = getNextTxnId();
        currentFeatures = [];
        amountInput.value = "";
        merchantInput.value = "";
    }
});

// Batch Processing
batchBtn.addEventListener('click', async () => {
    const file = csvInput.files[0];
    if (!file) return alert("Please select a CSV file first.");
    
    const formData = new FormData();
    formData.append("file", file);

    overlay.classList.remove('hidden');
    resultCard.classList.add('hidden');
    document.querySelector('.scan-pcas').innerText = "Processing Bulk CSV Dataset...";

    const startTime = performance.now();
    try {
        const response = await fetch('/verify/batch', { method: 'POST', body: formData });
        if (!response.ok) {
            const errJson = await response.json();
            throw new Error(errJson.error || "Batch verification failed");
        }
        
        const data = await response.json();
        latencyMetric.innerText = `${Math.round(performance.now() - startTime)}ms`;
        
        data.results.forEach(res => {
            addToLiveFeed(res, { amount: 0, merchant: "Bulk Import" }); 
        });

        resultCard.className = `result-card glass-panel status-legit`;
        resultStatusTitle.innerText = "📊 BATCH COMPLETE";
        resultScore.innerText = `${data.total_processed} Scanned`;
        resultMessage.innerText = `Found ${data.fraud_count} Fraudulent and ${data.legit_count} Legitimate transactions in ${latencyMetric.innerText}.`;
        riskBar.style.width = "100%";
        resultCard.classList.remove('hidden');

    } catch (err) {
        console.error(err);
        alert(err.message);
    } finally {
        overlay.classList.add('hidden');
        document.querySelector('.scan-pcas').innerText = "Extracting 30 PCA features";
        csvInput.value = "";
    }
});

function displayResult(result) {
    const isFraud = result.status === 'Fraud';
    resultCard.className = `result-card glass-panel ${isFraud ? 'status-fraud' : 'status-legit'}`;
    resultStatusTitle.innerText = isFraud ? '🚨 CRITICAL FRAUD BLOCKED' : '✅ LEGITIMATE TRANSACTION';
    const percent = (result.confidence_score * 100).toFixed(2);
    resultScore.innerText = `${percent}% Risk Score`;
    resultMessage.innerText = result.message;
    setTimeout(() => { riskBar.style.width = `${percent}%`; }, 100);
}

function addToLiveFeed(result, requestData) {
    const isFraud = result.status === 'Fraud';
    const logContainer = isFraud ? fraudLog : legitLog;
    
    if (logContainer.querySelector('.empty-log')) {
        logContainer.innerHTML = "";
    }

    const merchantStr = requestData?.merchant || "Bulk Import";
    const amountStr = requestData?.amount ? formatter.format(requestData.amount) : "N/A";

    const logItem = document.createElement('div');
    logItem.className = `log-item ${isFraud ? 'fraud' : 'legit'}`;
    logItem.innerHTML = `
        <div class="log-info">
            <span class="log-id">${result.transaction_id}</span>
            <span class="log-merchant">${merchantStr}</span>
        </div>
        <div class="log-meta">
            <span class="log-score">${(result.confidence_score * 100).toFixed(1)}% RISK</span>
            <span class="log-amount">${amountStr}</span>
        </div>
    `;

    logContainer.prepend(logItem);
    
    const counter = isFraud ? fraudCountLabel : legitCountLabel;
    counter.innerText = parseInt(counter.innerText) + 1;
}
