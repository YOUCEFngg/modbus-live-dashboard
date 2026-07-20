const ws = new WebSocket(`ws://${window.location.host}/ws`);
const statusEl = document.getElementById('status');
const metricsEl = document.getElementById('metrics');

let chart;
const chartData = {
    labels: [],
    datasets: []
};

// WebSocket connection
ws.onopen = () => {
    statusEl.textContent = 'Connected';
    statusEl.className = 'status connected';
};

ws.onclose = () => {
    statusEl.textContent = 'Disconnected';
    statusEl.className = 'status disconnected';
};

ws.onmessage = (event) => {
    const msg = JSON.parse(event.data);
    if (msg.type === 'metric') {
        updateMetric(msg);
        updateChart(msg);
    }
};

// Track metrics
const metrics = new Map();

function updateMetric(msg) {
    const key = `${msg.device_id}-${msg.register}`;
    
    if (!metrics.has(key)) {
        // Create new card
        const card = document.createElement('div');
        card.className = 'metric-card';
        card.id = `card-${key}`;
        card.innerHTML = `
            <h3>${msg.device_id} - ${msg.register}</h3>
            <div class="value">--</div>
            <div class="unit">${msg.unit}</div>
        `;
        metricsEl.appendChild(card);
        metrics.set(key, card);
        
        // Add to chart
        chartData.datasets.push({
            label: `${msg.device_id}: ${msg.register}`,
            data: [],
            borderColor: getColor(chartData.datasets.length),
            tension: 0.4
        });
    }
    
    // Update value
    const card = metrics.get(key);
    card.querySelector('.value').textContent = msg.value.toFixed(2);
}

function updateChart(msg) {
    const label = new Date(msg.timestamp).toLocaleTimeString();
    
    if (!chartData.labels.includes(label)) {
        chartData.labels.push(label);
        if (chartData.labels.length > 20) {
            chartData.labels.shift();
        }
    }
    
    const datasetIndex = Array.from(metrics.keys()).indexOf(`${msg.device_id}-${msg.register}`);
    if (datasetIndex >= 0) {
        const dataset = chartData.datasets[datasetIndex];
        dataset.data.push(msg.value);
        if (dataset.data.length > 20) {
            dataset.data.shift();
        }
    }
    
    chart.update('none');
}

function getColor(index) {
    const colors = ['#00d26a', '#3498db', '#e74c3c', '#f39c12', '#9b59b6'];
    return colors[index % colors.length];
}

// Initialize chart
chart = new Chart(document.getElementById('mainChart'), {
    type: 'line',
    data: chartData,
    options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: false,
        plugins: {
            legend: {
                labels: { color: '#fff' }
            }
        },
        scales: {
            x: {
                ticks: { color: '#888' },
                grid: { color: '#333' }
            },
            y: {
                ticks: { color: '#888' },
                grid: { color: '#333' }
            }
        }
    }
});