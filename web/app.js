const API_BASE = '/api/v1';
const AUTH_TOKEN = 'secret-goprobe-token';

async function submitTask() {
    const url = document.getElementById('url').value;
    const method = document.getElementById('method').value;
    const concurrency = parseInt(document.getElementById('concurrency').value);
    const duration = document.getElementById('duration').value;

    const payload = {
        url,
        method,
        concurrency,
        duration
    };

    try {
        const response = await fetch(`${API_BASE}/task`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${AUTH_TOKEN}`
            },
            body: JSON.stringify(payload)
        });

        if (response.ok) {
            alert('Task submitted successfully!');
            fetchTasks();
        } else {
            alert('Failed to submit task');
        }
    } catch (error) {
        console.error('Error:', error);
        alert('Network error');
    }
}

async function fetchTasks() {
    try {
        const response = await fetch(`${API_BASE}/tasks`, {
            headers: {
                'Authorization': `Bearer ${AUTH_TOKEN}`
            }
        });
        
        if (!response.ok) return;

        const tasks = await response.json();
        const tbody = document.getElementById('taskTable');
        tbody.innerHTML = '';

        tasks.forEach(task => {
            const tr = document.createElement('tr');
            
            // Find result if exists (merged in API or separate? For now assume API returns merged or we find it)
            // Simplified: API should return Task with mapped Result
            
            let statusClass = 'status-pending';
            if (task.status === 'Running') statusClass = 'status-running';
            if (task.status === 'Completed') statusClass = 'status-completed';

            // Safe defaults
            const rps = task.rps ? task.rps.toFixed(2) : '-';
            const p99 = task.p99 ? task.p99 : '-';

            tr.innerHTML = `
                <td style="font-family: monospace; color: var(--accent);">${task.id}</td>
                <td style="max-width: 300px; overflow: hidden; text-overflow: ellipsis;">${task.url}</td>
                <td>${task.concurrency}</td>
                <td><span class="status-badge ${statusClass}">${task.status}</span></td>
                <td>${rps}</td>
                <td>${p99}</td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error fetching tasks:', error);
    }
}

// Poll every 5 seconds
setInterval(fetchTasks, 5000);
fetchTasks();
