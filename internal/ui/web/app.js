const state = {
    origin: null,
    dest: null,
    edges: [],
    currentRoute: null,
    previousRoute: null,
    isOffline: false,
    map: null,
    markers: { a: null, b: null, signs: [] },
    polylines: { active: null, previous: null, edges: [] },
    animTimer: null,
    canvasBounds: null,
    view: {
        scale: 1,
        offsetX: 0,
        offsetY: 0,
        dragging: false,
        dragged: false,
        lastX: 0,
        lastY: 0,
        hoverVertex: null
    }
};

async function init() {
    document.getElementById('btn-clear').addEventListener('click', clearSelection);

    try {
        await refreshStats();
        await loadEdges();
        await renderBlockedList();
    } catch {
        enableOfflineMode('Servidor Desconectado');
        showAlert('Não foi possível conectar ao backend Go. Verifique se "go run ./cmd/app" está rodando.');
        return;
    }

    try {
        const res = await fetch('/api/config');
        const cfg = await res.json();
        if (!cfg.mapsApiKey) {
            enableOfflineMode('Modo Offline (Sem API Key)');
            return;
        }
        loadGoogleMapsScript(cfg.mapsApiKey);
    } catch {
        enableOfflineMode('Modo Offline');
    }
}

function loadGoogleMapsScript(apiKey) {
    window.initGoogleMap = () => {
        setBadge('Google Maps Ativo', false);
        setupGoogleMap();
    };

    const script = document.createElement('script');
    script.src = `https://maps.googleapis.com/maps/api/js?key=${encodeURIComponent(apiKey)}&loading=async&libraries=marker&callback=initGoogleMap`;
    script.async = true;
    script.onerror = () => enableOfflineMode('Modo Offline (Falha de Rede)');
    document.head.appendChild(script);
}

function setBadge(text, offline) {
    const badge = document.getElementById('mode-badge');
    badge.textContent = text;
    badge.classList.toggle('offline', offline);
}

function isEdgeOnActiveRoute(edge) {
    if (!state.currentRoute || !state.currentRoute.path || state.currentRoute.path.length < 2) {
        return false;
    }
    const path = state.currentRoute.path;
    for (let i = 0; i < path.length - 1; i++) {
        const u = path[i].ID;
        const v = path[i + 1].ID;
        if ((edge.from === u && edge.to === v) || (edge.from === v && edge.to === u)) {
            return true;
        }
    }
    return false;
}

function shouldShowSign(edge) {
    return edge.blocked || isEdgeOnActiveRoute(edge);
}

function setupGoogleMap() {
    const bounds = new google.maps.LatLngBounds();
    state.edges.forEach(e => {
        bounds.extend({ lat: e.fromLat, lng: e.fromLon });
        bounds.extend({ lat: e.toLat, lng: e.toLon });
    });

    state.map = new google.maps.Map(document.getElementById('google-map'), {
        center: bounds.getCenter(),
        zoom: 16,
        streetViewControl: false,
        mapTypeControl: false,
        styles: [
            { featureType: 'poi.business', stylers: [{ visibility: 'off' }] }
        ]
    });
    state.map.fitBounds(bounds);

    state.map.addListener('click', (e) => {
        handleMapClick(e.latLng.lat(), e.latLng.lng());
    });

    drawGoogleEdges();
}

function drawGoogleEdges() {
    state.polylines.edges.forEach(p => p.setMap(null));
    state.polylines.edges = [];
    state.markers.signs.forEach(m => m.setMap(null));
    state.markers.signs = [];

    const seen = new Set();
    state.edges.forEach(edge => {
        const key = [Math.min(edge.from, edge.to), Math.max(edge.from, edge.to)].join('-');
        if (seen.has(key)) return;
        seen.add(key);

        const line = new google.maps.Polyline({
            path: [
                { lat: edge.fromLat, lng: edge.fromLon },
                { lat: edge.toLat, lng: edge.toLon }
            ],
            strokeColor: edge.blocked ? '#ef4444' : '#64748b',
            strokeOpacity: edge.blocked ? 0.9 : 0.45,
            strokeWeight: edge.blocked ? 5 : 4,
            clickable: false,
            icons: edge.blocked ? [{
                icon: { path: 'M 0,-1 0,1', strokeOpacity: 1, scale: 3 },
                offset: '0',
                repeat: '12px'
            }] : [],
            map: state.map
        });
        state.polylines.edges.push(line);

        if (shouldShowSign(edge)) {
            const midLat = (edge.fromLat + edge.toLat) / 2;
            const midLon = (edge.fromLon + edge.toLon) / 2;

            const signMarker = new google.maps.Marker({
                position: { lat: midLat, lng: midLon },
                map: state.map,
                title: edge.blocked ? `Liberar ${edge.street}` : `Interditar ${edge.street}`,
                label: {
                    text: '⛔',
                    fontSize: edge.blocked ? '18px' : '15px'
                },
                icon: {
                    path: google.maps.SymbolPath.CIRCLE,
                    scale: 13,
                    fillColor: edge.blocked ? '#dc2626' : '#1e293b',
                    fillOpacity: edge.blocked ? 1 : 0.9,
                    strokeColor: edge.blocked ? '#ffffff' : '#38bdf8',
                    strokeWeight: 1.5
                }
            });

            signMarker.addListener('click', () => {
                toggleBlock(edge.from, edge.to, !edge.blocked);
            });

            state.markers.signs.push(signMarker);
        }
    });
}

function enableOfflineMode(label) {
    state.isOffline = true;
    setBadge(label, true);
    document.getElementById('google-map').classList.add('hidden');
    const canvas = document.getElementById('offline-canvas');
    canvas.classList.remove('hidden');
    canvas.addEventListener('contextmenu', e => e.preventDefault());

    const resize = () => {
        canvas.width = canvas.parentElement.clientWidth;
        canvas.height = canvas.parentElement.clientHeight;
        drawOfflineCanvas();
    };
    window.addEventListener('resize', resize);
    resize();

    canvas.addEventListener('wheel', (e) => {
        e.preventDefault();
        const rect = canvas.getBoundingClientRect();
        const mx = e.clientX - rect.left;
        const my = e.clientY - rect.top;

        const zoomFactor = e.deltaY < 0 ? 1.18 : 1 / 1.18;
        const nextScale = Math.min(12, Math.max(0.5, state.view.scale * zoomFactor));
        const ratio = nextScale / state.view.scale;

        state.view.offsetX = mx - ratio * (mx - state.view.offsetX);
        state.view.offsetY = my - ratio * (my - state.view.offsetY);
        state.view.scale = nextScale;
        drawOfflineCanvas();
    }, { passive: false });

    canvas.addEventListener('mousedown', (e) => {
        const rect = canvas.getBoundingClientRect();
        state.view.dragging = true;
        state.view.dragged = false;
        state.view.lastX = e.clientX - rect.left;
        state.view.lastY = e.clientY - rect.top;
        canvas.style.cursor = 'grabbing';
    });

    window.addEventListener('mouseup', () => {
        if (!state.view.dragging) return;
        state.view.dragging = false;
        canvas.style.cursor = 'crosshair';
    });

    canvas.addEventListener('mousemove', (e) => {
        const rect = canvas.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;

        if (state.view.dragging) {
            const dx = x - state.view.lastX;
            const dy = y - state.view.lastY;
            if (Math.hypot(dx, dy) > 4) {
                state.view.dragged = true;
            }
            state.view.offsetX += dx;
            state.view.offsetY += dy;
            state.view.lastX = x;
            state.view.lastY = y;
            drawOfflineCanvas();
            return;
        }

        const hoveredSign = findClickedSignButton(x, y);
        state.view.hoverVertex = hoveredSign ? null : findClosestScreenVertex(x, y, 16);
        canvas.style.cursor = hoveredSign ? 'pointer' : (state.view.hoverVertex ? 'pointer' : 'crosshair');
        drawOfflineCanvas();
    });

    canvas.addEventListener('click', (e) => {
        if (state.view.dragged) {
            state.view.dragged = false;
            return;
        }

        const rect = canvas.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;

        const clickedSign = findClickedSignButton(x, y);
        if (clickedSign) {
            toggleBlock(clickedSign.from, clickedSign.to, !clickedSign.blocked);
            return;
        }

        const { lat, lon } = canvasToLatLon(x, y, canvas.width, canvas.height);
        handleMapClick(lat, lon);
    });
}

function computeCanvasBounds() {
    let minLat = Infinity, maxLat = -Infinity, minLon = Infinity, maxLon = -Infinity;
    state.edges.forEach(e => {
        minLat = Math.min(minLat, e.fromLat, e.toLat);
        maxLat = Math.max(maxLat, e.fromLat, e.toLat);
        minLon = Math.min(minLon, e.fromLon, e.toLon);
        maxLon = Math.max(maxLon, e.fromLon, e.toLon);
    });
    state.canvasBounds = { minLat, maxLat, minLon, maxLon };
}

function baseLatLonToScreen(lat, lon, w, h) {
    if (!state.canvasBounds) computeCanvasBounds();
    const { minLat, maxLat, minLon, maxLon } = state.canvasBounds;
    const pad = 60;
    const x = pad + ((lon - minLon) / (maxLon - minLon || 1)) * (w - pad * 2);
    const y = h - pad - ((lat - minLat) / (maxLat - minLat || 1)) * (h - pad * 2);
    return { x, y };
}

function latLonToCanvas(lat, lon, w, h) {
    const base = baseLatLonToScreen(lat, lon, w, h);
    return {
        x: base.x * state.view.scale + state.view.offsetX,
        y: base.y * state.view.scale + state.view.offsetY
    };
}

function canvasToLatLon(x, y, w, h) {
    if (!state.canvasBounds) computeCanvasBounds();
    const { minLat, maxLat, minLon, maxLon } = state.canvasBounds;
    const pad = 60;
    const baseX = (x - state.view.offsetX) / state.view.scale;
    const baseY = (y - state.view.offsetY) / state.view.scale;
    const lon = minLon + ((baseX - pad) / (w - pad * 2)) * (maxLon - minLon);
    const lat = minLat + ((h - pad - baseY) / (h - pad * 2)) * (maxLat - minLat);
    return { lat, lon };
}

function getNodeStreetLabel(nodeId) {
    const streets = [];
    const seen = new Set();

    for (const e of state.edges) {
        if ((e.from === nodeId || e.to === nodeId) && e.street) {
            const name = e.street.trim();
            if (name && !seen.has(name)) {
                seen.add(name);
                streets.push(name);
            }
        }
    }

    if (streets.length >= 2) {
        return `${streets[0]} x ${streets[1]}`;
    }
    if (streets.length === 1) {
        return streets[0];
    }
    return `#${nodeId}`;
}

function findClosestScreenVertex(mx, my, maxDist) {
    const canvas = document.getElementById('offline-canvas');
    const seen = new Set();
    let best = null;
    let bestDist = maxDist;

    for (const e of state.edges) {
        const candidates = [
            { ID: e.from, Lat: e.fromLat, Lon: e.fromLon },
            { ID: e.to, Lat: e.toLat, Lon: e.toLon }
        ];
        for (const v of candidates) {
            if (seen.has(v.ID)) continue;
            seen.add(v.ID);
            const pt = latLonToCanvas(v.Lat, v.Lon, canvas.width, canvas.height);
            const d = Math.hypot(mx - pt.x, my - pt.y);
            if (d <= bestDist) {
                bestDist = d;
                best = {
                    ...v,
                    Name: getNodeStreetLabel(v.ID)
                };
            }
        }
    }
    return best;
}

function findClickedSignButton(mx, my) {
    const canvas = document.getElementById('offline-canvas');
    for (const e of state.edges) {
        if (!shouldShowSign(e)) continue;
        const p1 = latLonToCanvas(e.fromLat, e.fromLon, canvas.width, canvas.height);
        const p2 = latLonToCanvas(e.toLat, e.toLon, canvas.width, canvas.height);
        const midX = (p1.x + p2.x) / 2;
        const midY = (p1.y + p2.y) / 2;
        if (Math.hypot(mx - midX, my - midY) <= 18) {
            return e;
        }
    }
    return null;
}

function drawOfflineCanvas() {
    const canvas = document.getElementById('offline-canvas');
    const ctx = canvas.getContext('2d');
    const w = canvas.width;
    const h = canvas.height;

    ctx.clearRect(0, 0, w, h);

    const uniqueEdges = [];
    const seen = new Set();
    const degreeMap = new Map();
    const streetsByNode = new Map();

    state.edges.forEach(e => {
        const key = [Math.min(e.from, e.to), Math.max(e.from, e.to)].join('-');
        if (seen.has(key)) return;
        seen.add(key);
        uniqueEdges.push(e);

        degreeMap.set(e.from, (degreeMap.get(e.from) || 0) + 1);
        degreeMap.set(e.to, (degreeMap.get(e.to) || 0) + 1);

        if (e.street) {
            if (!streetsByNode.has(e.from)) streetsByNode.set(e.from, new Set());
            if (!streetsByNode.has(e.to)) streetsByNode.set(e.to, new Set());
            streetsByNode.get(e.from).add(e.street);
            streetsByNode.get(e.to).add(e.street);
        }
    });

    uniqueEdges.forEach(e => {
        const p1 = latLonToCanvas(e.fromLat, e.fromLon, w, h);
        const p2 = latLonToCanvas(e.toLat, e.toLon, w, h);

        ctx.save();
        ctx.beginPath();
        ctx.moveTo(p1.x, p1.y);
        ctx.lineTo(p2.x, p2.y);
        if (e.blocked) {
            ctx.strokeStyle = '#ef4444';
            ctx.setLineDash([8, 6]);
            ctx.lineWidth = Math.max(2.5, Math.min(6, 3.5 * Math.sqrt(state.view.scale)));
        } else {
            ctx.strokeStyle = '#475569';
            ctx.lineWidth = Math.max(1.2, Math.min(4.5, 2 * Math.sqrt(state.view.scale)));
        }
        ctx.stroke();
        ctx.restore();
    });

    if (state.previousRoute && state.previousRoute.path) {
        drawCanvasPath(ctx, state.previousRoute.path, w, h, 'rgba(148, 163, 184, 0.45)', 8);
    }
    if (state.currentRoute && state.currentRoute.path) {
        drawCanvasPath(ctx, state.currentRoute.path, w, h, '#38bdf8', 5);
    }

    uniqueEdges.forEach(e => {
        if (!shouldShowSign(e)) return;
        const p1 = latLonToCanvas(e.fromLat, e.fromLon, w, h);
        const p2 = latLonToCanvas(e.toLat, e.toLon, w, h);
        const midX = (p1.x + p2.x) / 2;
        const midY = (p1.y + p2.y) / 2;

        ctx.save();
        ctx.beginPath();
        ctx.arc(midX, midY, 15, 0, Math.PI * 2);
        ctx.fillStyle = e.blocked ? '#dc2626' : '#0f172a';
        ctx.fill();
        ctx.lineWidth = 2;
        ctx.strokeStyle = e.blocked ? '#ffffff' : '#38bdf8';
        ctx.stroke();

        ctx.font = '15px sans-serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText('⛔', midX, midY + 1);
        ctx.restore();
    });

    const drawnNodes = new Set();
    uniqueEdges.forEach(e => {
        [
            { id: e.from, lat: e.fromLat, lon: e.fromLon },
            { id: e.to, lat: e.toLat, lon: e.toLon }
        ].forEach(n => {
            if (drawnNodes.has(n.id)) return;
            drawnNodes.add(n.id);

            const degree = degreeMap.get(n.id) || 0;
            const streetCount = streetsByNode.get(n.id)?.size || 0;
            const isIntersection = degree >= 3 || streetCount >= 2;

            const isOrigin = state.origin && state.origin.ID === n.id;
            const isDest = state.dest && state.dest.ID === n.id;
            const isHover = state.view.hoverVertex && state.view.hoverVertex.ID === n.id;

            if (!isIntersection && !isOrigin && !isDest && !isHover) {
                return;
            }

            const { x, y } = latLonToCanvas(n.lat, n.lon, w, h);

            let color = '#e2e8f0';
            let radius = 4.5;
            if (isHover) { color = '#38bdf8'; radius = 7; }
            if (isOrigin) { color = '#16a34a'; radius = 10; }
            if (isDest) { color = '#dc2626'; radius = 10; }

            ctx.beginPath();
            ctx.arc(x, y, radius, 0, Math.PI * 2);
            ctx.fillStyle = color;
            ctx.fill();
            ctx.strokeStyle = '#0f172a';
            ctx.lineWidth = 1.5;
            ctx.stroke();

            if (isOrigin || isDest || isHover) {
                const streetText = isHover ? state.view.hoverVertex.Name : getNodeStreetLabel(n.id);
                const label = isOrigin ? `A — ${streetText}` : isDest ? `B — ${streetText}` : streetText;

                ctx.save();
                ctx.font = 'bold 12px sans-serif';
                ctx.textAlign = 'center';
                ctx.textBaseline = 'alphabetic';

                const textWidth = ctx.measureText(label).width;
                const boxW = textWidth + 14;
                const boxH = 22;
                const boxX = x - boxW / 2;
                const boxY = y - 32;

                ctx.fillStyle = 'rgba(15, 23, 42, 0.92)';
                ctx.strokeStyle = isOrigin ? '#16a34a' : isDest ? '#dc2626' : '#38bdf8';
                ctx.lineWidth = 1.5;
                ctx.beginPath();
                ctx.roundRect(boxX, boxY, boxW, boxH, 6);
                ctx.fill();
                ctx.stroke();

                ctx.fillStyle = '#f8fafc';
                ctx.fillText(label, x, boxY + 15);
                ctx.restore();
            }
        });
    });
}

function drawCanvasPath(ctx, path, w, h, color, width) {
    if (path.length < 2) return;
    ctx.save();
    ctx.beginPath();
    path.forEach((pt, idx) => {
        const { x, y } = latLonToCanvas(pt.Lat, pt.Lon, w, h);
        if (idx === 0) ctx.moveTo(x, y);
        else ctx.lineTo(x, y);
    });
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.stroke();
    ctx.restore();
}

async function handleMapClick(lat, lon) {
    const res = await fetch(`/api/nearest?lat=${lat}&lon=${lon}`);
    const vertex = await res.json();
    if (vertex.error) return;

    if (!state.origin || (state.origin && state.dest)) {
        state.origin = vertex;
        state.dest = null;
        state.currentRoute = null;
        state.previousRoute = null;
        document.getElementById('label-origin').textContent = `#${vertex.ID} — ${vertex.Name}`;
        document.getElementById('label-dest').textContent = 'Selecione o destino...';
        document.getElementById('route-card').classList.add('hidden');
        hideAlert();
        updateMarkers();
        if (state.isOffline) {
            drawOfflineCanvas();
        } else {
            drawGoogleEdges();
        }
        return;
    }

    state.dest = vertex;
    document.getElementById('label-dest').textContent = `#${vertex.ID} — ${vertex.Name}`;
    updateMarkers();
    await calculateRoute(false);
}

function updateMarkers() {
    if (state.isOffline) return;

    if (state.markers.a) state.markers.a.setMap(null);
    if (state.markers.b) state.markers.b.setMap(null);

    if (state.origin) {
        state.markers.a = new google.maps.Marker({
            position: { lat: state.origin.Lat, lng: state.origin.Lon },
            map: state.map,
            label: { text: 'A', color: '#fff', fontWeight: 'bold' },
            icon: {
                path: google.maps.SymbolPath.CIRCLE,
                scale: 12,
                fillColor: '#16a34a',
                fillOpacity: 1,
                strokeColor: '#fff',
                strokeWeight: 2
            }
        });
    }

    if (state.dest) {
        state.markers.b = new google.maps.Marker({
            position: { lat: state.dest.Lat, lng: state.dest.Lon },
            map: state.map,
            label: { text: 'B', color: '#fff', fontWeight: 'bold' },
            icon: {
                path: google.maps.SymbolPath.CIRCLE,
                scale: 12,
                fillColor: '#dc2626',
                fillOpacity: 1,
                strokeColor: '#fff',
                strokeWeight: 2
            }
        });
    }
}

async function calculateRoute(keepComparison) {
    if (!state.origin || !state.dest) return;

    if (keepComparison && state.currentRoute) {
        state.previousRoute = state.currentRoute;
    } else {
        state.previousRoute = null;
    }

    const res = await fetch(`/api/route?from=${state.origin.ID}&to=${state.dest.ID}`);
    const data = await res.json();

    if (data.error) {
        state.currentRoute = null;
        clearPolylines();
        document.getElementById('route-card').classList.add('hidden');
        showAlert(data.error);
        if (state.isOffline) {
            drawOfflineCanvas();
        } else {
            drawGoogleEdges();
        }
        return;
    }

    hideAlert();
    state.currentRoute = data;
    renderRoutePanel(data);

    if (state.isOffline) {
        drawOfflineCanvas();
    } else {
        drawGoogleEdges();
        drawGoogleRoute(data.path);
    }
}

function drawGoogleRoute(path) {
    clearPolylines();

    if (state.previousRoute && state.previousRoute.path) {
        state.polylines.previous = new google.maps.Polyline({
            path: state.previousRoute.path.map(p => ({ lat: p.Lat, lng: p.Lon })),
            strokeColor: '#94a3b8',
            strokeOpacity: 0.5,
            strokeWeight: 8,
            clickable: false,
            map: state.map
        });
    }

    const coords = path.map(p => ({ lat: p.Lat, lng: p.Lon }));
    state.polylines.active = new google.maps.Polyline({
        path: [],
        strokeColor: '#2563eb',
        strokeOpacity: 0.95,
        strokeWeight: 6,
        clickable: false,
        map: state.map
    });

    let idx = 0;
    state.animTimer = setInterval(() => {
        if (idx >= coords.length) {
            clearInterval(state.animTimer);
            return;
        }
        state.polylines.active.getPath().push(new google.maps.LatLng(coords[idx].lat, coords[idx].lng));
        idx++;
    }, 120);
}

function clearPolylines() {
    if (state.animTimer) clearInterval(state.animTimer);
    if (state.polylines.active) state.polylines.active.setMap(null);
    if (state.polylines.previous) state.polylines.previous.setMap(null);
}

function renderRoutePanel(data) {
    const card = document.getElementById('route-card');
    card.classList.remove('hidden');

    document.getElementById('metric-distance').textContent = formatDistance(data.totalDistance);
    document.getElementById('metric-vertices').textContent = data.path.length;

    const diffEl = document.getElementById('metric-diff');
    if (state.previousRoute && state.previousRoute.totalDistance !== data.totalDistance) {
        const delta = data.totalDistance - state.previousRoute.totalDistance;
        const sign = delta > 0 ? '+' : '';
        diffEl.textContent = `${sign}${formatDistance(delta)} vs. anterior`;
        diffEl.classList.remove('hidden');
    } else {
        diffEl.classList.add('hidden');
    }

    const list = document.getElementById('street-list');
    list.innerHTML = '';

    const groups = [];
    for (let i = 0; i < data.path.length - 1; i++) {
        const street = data.streets[i] || 'Via sem nome';
        const last = groups[groups.length - 1];
        if (last && last.street === street) {
            last.segments.push(i);
        } else {
            groups.push({ street, segments: [i] });
        }
    }

    groups.forEach((group, index) => {
        const middle = group.segments[Math.floor(group.segments.length / 2)];
        const u = data.path[middle].ID;
        const v = data.path[middle + 1].ID;
        const count = group.segments.length;
        const detail = count > 1 ? ` <small>(${count} trechos)</small>` : '';

        const li = document.createElement('li');
        li.className = 'street-item';
        li.innerHTML = `
      <span>${index + 1}. ${group.street}${detail}</span>
      <button class="btn-sign" title="Interditar via" onclick="toggleBlock(${u}, ${v}, true)">⛔</button>
    `;
        list.appendChild(li);
    });
}

function formatDistance(meters) {
    const abs = Math.abs(meters);
    const prefix = meters < 0 ? '-' : '';
    if (abs >= 1000) {
        return `${prefix}${(abs / 1000).toFixed(2).replace('.', ',')} km`;
    }
    return `${prefix}${Math.round(abs)} m`;
}

window.toggleBlock = async function(from, to, shouldBlock) {
    const url = shouldBlock ? '/api/block' : '/api/unblock';
    await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ from, to })
    });

    await loadEdges();
    await refreshStats();
    await renderBlockedList();

    if (state.origin && state.dest) {
        await calculateRoute(shouldBlock);
    } else if (state.isOffline) {
        drawOfflineCanvas();
    } else {
        drawGoogleEdges();
    }
};

async function loadEdges() {
    const res = await fetch('/api/edges');
    state.edges = await res.json();
}

async function refreshStats() {
    const res = await fetch('/api/stats');
    const stats = await res.json();
    document.getElementById('stat-vertices').textContent = stats.vertices;
    document.getElementById('stat-edges').textContent = stats.edges;
    document.getElementById('stat-blocked').textContent = stats.blocked;
}

async function renderBlockedList() {
    const res = await fetch('/api/blocked');
    const list = await res.json();
    const ul = document.getElementById('blocked-list');
    ul.innerHTML = '';

    if (!list.length) {
        ul.innerHTML = '<li class="empty">Nenhuma via interditada</li>';
        return;
    }

    list.forEach(edge => {
        const li = document.createElement('li');
        li.innerHTML = `
      <span>⛔ ${edge.street} (${edge.from}↔${edge.to})</span>
      <button class="btn btn-success" onclick="toggleBlock(${edge.from}, ${edge.to}, false)">Liberar</button>
    `;
        ul.appendChild(li);
    });
}

function clearSelection() {
    state.origin = null;
    state.dest = null;
    state.currentRoute = null;
    state.previousRoute = null;
    document.getElementById('label-origin').textContent = 'Não selecionado';
    document.getElementById('label-dest').textContent = 'Não selecionado';
    document.getElementById('route-card').classList.add('hidden');
    hideAlert();
    clearPolylines();
    updateMarkers();
    if (state.isOffline) {
        drawOfflineCanvas();
    } else {
        drawGoogleEdges();
    }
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