// pixdrop - simple file sharing

const uploadArea = document.getElementById('upload-area');
const fileInput = document.getElementById('file-input');
const fileList = document.getElementById('file-list');
const urlEl = document.getElementById('url');
const copyBtn = document.getElementById('copy-btn');

// Show URL
urlEl.textContent = window.location.href;

// Copy button
copyBtn.onclick = () => {
    navigator.clipboard.writeText(window.location.href);
    copyBtn.textContent = 'Copied!';
    setTimeout(() => copyBtn.textContent = 'Copy', 1500);
};

// Upload area click
uploadArea.onclick = () => fileInput.click();

// Drag & drop
uploadArea.ondragover = (e) => {
    e.preventDefault();
    uploadArea.classList.add('dragover');
};
uploadArea.ondragleave = () => uploadArea.classList.remove('dragover');
uploadArea.ondrop = (e) => {
    e.preventDefault();
    uploadArea.classList.remove('dragover');
    handleFiles(e.dataTransfer.files);
};

fileInput.onchange = () => handleFiles(fileInput.files);

// Upload with simple progress
async function handleFiles(files) {
    for (const file of files) {
        await uploadFile(file);
    }
    loadFiles();
}

function uploadFile(file) {
    return new Promise((resolve) => {
        const xhr = new XMLHttpRequest();
        const formData = new FormData();
        formData.append('files', file);

        // Show progress
        const progressId = 'progress-' + Date.now();
        showProgress(file.name, progressId);

        xhr.upload.onprogress = (e) => {
            if (e.lengthComputable) {
                const pct = Math.round((e.loaded / e.total) * 100);
                updateProgress(progressId, pct);
            }
        };

        xhr.onload = () => {
            hideProgress(progressId);
            resolve();
        };

        xhr.onerror = () => {
            hideProgress(progressId);
            alert('Upload failed: ' + file.name);
            resolve();
        };

        xhr.open('POST', '/api/upload');
        xhr.send(formData);
    });
}

function showProgress(name, id) {
    const div = document.createElement('div');
    div.id = id;
    div.className = 'upload-item';
    div.innerHTML = `
        <span class="upload-name">${name}</span>
        <div class="progress-bar"><div class="progress-fill" style="width:0%"></div></div>
        <span class="upload-pct">0%</span>
    `;
    document.getElementById('upload-progress').classList.remove('hidden');
    document.querySelector('.progress-bubbles').appendChild(div);
}

function updateProgress(id, pct) {
    const el = document.getElementById(id);
    if (el) {
        el.querySelector('.progress-fill').style.width = pct + '%';
        el.querySelector('.upload-pct').textContent = pct + '%';
    }
}

function hideProgress(id) {
    const el = document.getElementById(id);
    if (el) el.remove();
    if (!document.querySelector('.progress-bubbles').children.length) {
        document.getElementById('upload-progress').classList.add('hidden');
    }
}

// Load file list
async function loadFiles() {
    try {
        const res = await fetch('/api/files');
        const files = await res.json();
        renderFiles(files);
    } catch (e) {
        console.error('Failed to load files', e);
    }
}

function renderFiles(files) {
    if (!files.length) {
        fileList.innerHTML = '<div class="empty-state">No files yet</div>';
        return;
    }

    fileList.innerHTML = files.map(f => `
        <div class="file-item" data-id="${f.id}">
            <div class="file-info">
                <span class="file-name">${escapeHtml(f.name)}</span>
                <span class="file-meta">${formatSize(f.size)} • ${new Date(f.time).toLocaleString()}</span>
            </div>
            <div class="file-actions">
                <a href="/api/download/${f.id}" class="btn-small" download>Download</a>
                <button class="btn-small btn-danger" onclick="deleteFile('${f.id}')">Delete</button>
            </div>
        </div>
    `).join('');
}

async function deleteFile(id) {
    if (!confirm('Delete this file?')) return;
    try {
        await fetch(`/api/files/${id}`, { method: 'DELETE' });
        loadFiles();
    } catch (e) {
        alert('Delete failed');
    }
}

function formatSize(bytes) {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    if (bytes < 1024 * 1024 * 1024) return (bytes / 1024 / 1024).toFixed(1) + ' MB';
    return (bytes / 1024 / 1024 / 1024).toFixed(2) + ' GB';
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Poll every 3 seconds
loadFiles();
setInterval(loadFiles, 3000);
