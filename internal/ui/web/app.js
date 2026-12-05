const state = {
    originId: null,
    destId: null,
    vertices: [],
    edges: [],
    currentRoute: null,
    canvasBounds: null
};

async function init() {
    await Promise.all([refreshStats(), loadVertices(), loadEdges()]);
    populateSelects();
    setupCanvas();

    document.getElementById('select-origin').addEventListener('change', (e) => {
        state.originId = e.target.value ? Number(e.target.value) : null;
        drawCanvas();
        if (state.originId && state.destId) calculateRoute();
    });

    document.getElementById('select-dest').addEventListener('change', (e) => {
        state.destId = e.target.value ? Number(e.target.value) : null;
        drawCanvas();
        if (state.originId && state.destId) calculateRoute();
    });

    document.getElementById('btn-route').addEventListener('click', calculateRoute);
    document.getElementById('btn-clear').addEventListener('click', clearSelection);
}

async function refreshStats() {
    const res = await fetch('/api/stats');
    const stats = await res.json();
    document.getElementById('stat-vertices').textContent = stats.vertices;
    document.getElementById('stat-edges').textContent = stats.edges;
}

async function loadVertices() {
    const res = await fetch('/api/vertices');
    state.vertices = await res.json();
}

async function loadEdges() {
    const res = await fetch('/api/edges');
    state.edges = await res.json();
}

function populateSelects() {
    const selOrigin = document.getElementById('select-origin');
    const selDest = document.getElementById('select-dest');

    state.vertices.forEach(v => {
        const label = `#${v.id} — ${v.name}`;
        selOrigin.add(new Option(label, v.id));
        selDest.add(new Option(label, v.id));
    });
}

function setupCanvas() {
    const canvas = document.getElementById('graph-canvas');
    const resize = () => {
        canvas.width = canvas.parentElement.clientWidth;
        canvas.height = canvas.parentElement.clientHeight;
        drawCanvas();
    };
    window.addEventListener('resize', resize);
    resize();

    canvas.addEventListener('click', async (e) => {
        const rect = canvas.getBoundingClientRect();
        const { lat, lon } = canvasToLatLon(e.clientX - rect.left, e.clientY - rect.top, canvas.width, canvas.height);
        const res = await fetch(`/api/nearest?lat=${lat}&lon=${lon}`);
        const v = await res.json();
        if (v.error) return;

        if (!state.originId || (state.originId && state.destId)) {
            state.originId = v.id;
            state.destId = null;
            state.currentRoute = null;
            document.getElementById('select-origin').value = String(v.id);
            document.getElementById('select-dest').value = '';
            document.getElementById('route-card').classList.add('hidden');
            hideAlert();
            drawCanvas();
            return;
        }

        state.destId = v.id;
        document.getElementById('select-dest').value = String(v.id);
        await calculateRoute();
    });
}

function computeCanvasBounds() {
    let minLat = Infinity, maxLat = -Infinity, minLon = Infinity, maxLon = -Infinity;
    state.vertices.forEach(v => {
        minLat = Math.min(minLat, v.lat);
        maxLat = Math.max(maxLat, v.lat);
        minLon = Math.min(minLon, v.lon);
        maxLon = Math.max(maxLon, v.lon);
    });
    state.canvasBounds = { minLat, maxLat, minLon, maxLon };
}

function latLonToCanvas(lat, lon, w, h) {
    if (!state.canvasBounds) computeCanvasBounds();
    const { minLat, maxLat, minLon, maxLon } = state.canvasBounds;
    const pad = 80;
    const x = pad + ((lon - minLon) / (maxLon - minLon || 1)) * (w - pad * 2);
    const y = h - pad - ((lat - minLat) / (maxLat - minLat || 1)) * (h - pad * 2);
    return { x, y };
}

function canvasToLatLon(x, y, w, h) {
    if (!state.canvasBounds) computeCanvasBounds();
    const { minLat, maxLat, minLon, maxLon } = state.canvasBounds;
    const pad = 80;
    const lon = minLon + ((x - pad) / (w - pad * 2)) * (maxLon - minLon);
    const lat = minLat + ((h - pad - y) / (h - pad * 2)) * (maxLat - minLat);
    return { lat, lon };
}

function drawCanvas() {
    const canvas = document.getElementById('graph-canvas');
    const ctx = canvas.getContext('2d');
    const w = canvas.width;
    const h = canvas.height;
    ctx.clearRect(0, 0, w, h);

    const seen = new Set();
    state.edges.forEach(e => {
        const key = [Math.min(e.from, e.to), Math.max(e.from, e.to)].join('-');
        if (seen.has(key)) return;
        seen.add(key);

        const p1 = latLonToCanvas(e.fromLat, e.fromLon, w, h);
        const p2 = latLonToCanvas(e.toLat, e.toLon, w, h);

        ctx.beginPath();
        ctx.moveTo(p1.x, p1.y);
        ctx.lineTo(p2.x, p2.y);
        ctx.strokeStyle = '#475569';
        ctx.lineWidth = 3;
        ctx.stroke();

        ctx.fillStyle = '#94a3b8';
        ctx.font = '11px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(e.street, (p1.x + p2.x) / 2, (p1.y + p2.y) / 2 - 8);
    });

    if (state.currentRoute && state.currentRoute.path && state.currentRoute.path.length > 1) {
        ctx.beginPath();
        state.currentRoute.path.forEach((pt, idx) => {
            const { x, y } = latLonToCanvas(pt.lat, pt.lon, w, h);
            if (idx === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
        });
        ctx.strokeStyle = '#38bdf8';
        ctx.lineWidth = 5;
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
        ctx.stroke();
    }

    state.vertices.forEach(v => {
        const { x, y } = latLonToCanvas(v.lat, v.lon, w, h);
        let color = '#e2e8f0';
        let radius = 7;
        if (state.originId === v.id) { color = '#16a34a'; radius = 11; }
        if (state.destId === v.id) { color = '#dc2626'; radius = 11; }

        ctx.beginPath();
        ctx.arc(x, y, radius, 0, Math.PI * 2);
        ctx.fillStyle = color;
        ctx.fill();
        ctx.strokeStyle = '#0f172a';
        ctx.lineWidth = 2;
        ctx.stroke();

        ctx.fillStyle = '#f8fafc';
        ctx.font = 'bold 12px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(`#${v.id}`, x, y - 14);
    });
}

async function calculateRoute() {
    if (!state.originId || !state.destId) {
        showAlert('Selecione um vértice de origem e um vértice de destino.');
        return;
    }

    const res = await fetch(`/api/route?from=${state.originId}&to=${state.destId}`);
    const data = await res.json();

    if (data.error) {
        state.currentRoute = null;
        document.getElementById('route-card').classList.add('hidden');
        showAlert(data.error);
        drawCanvas();
        return;
    }

    hideAlert();
    state.currentRoute = data;
    renderRoutePanel(data);
    drawCanvas();
}

function renderRoutePanel(data) {
    document.getElementById('route-card').classList.remove('hidden');
    const meters = Math.round(data.totalDistance);
    const km = (data.totalDistance / 1000).toFixed(2).replace('.', ',');
    document.getElementById('metric-distance').textContent = `${meters} m (${km} km)`;
    document.getElementById('metric-vertices').textContent = data.path.length;

    const list = document.getElementById('street-list');
    list.innerHTML = '';
    for (let i = 0; i < data.path.length - 1; i++) {
        const li = document.createElement('li');
        li.className = 'street-item';
        li.textContent = `${i + 1}. ${data.streets[i]} (#${data.path[i].id} → #${data.path[i + 1].id})`;
        list.appendChild(li);
    }
}

function clearSelection() {
    state.originId = null;
    state.destId = null;
    state.currentRoute = null;
    document.getElementById('select-origin').value = '';
    document.getElementById('select-dest').value = '';
    document.getElementById('route-card').classList.add('hidden');
    hideAlert();
    drawCanvas();
}

function showAlert(msg) {
    const box = document.getElementById('alert-box');
    box.textContent = msg;
    box.classList.remove('hidden');
}

function hideAlert() {
    document.getElementById('alert-box').classList.add('hidden');
}

init();