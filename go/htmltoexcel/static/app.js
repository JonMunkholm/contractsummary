document.getElementById('convert-btn').addEventListener('click', async () => {
    const html = document.getElementById('html-input').value;
    const status = document.getElementById('status');
    const btn = document.getElementById('convert-btn');

    if (!html.trim()) {
        status.textContent = 'Please paste some HTML first.';
        status.className = 'status error';
        return;
    }

    btn.disabled = true;
    btn.textContent = 'Converting...';
    status.textContent = '';
    status.className = 'status';

    try {
        const response = await fetch('/convert', {
            method: 'POST',
            headers: { 'Content-Type': 'text/html' },
            body: html
        });

        if (!response.ok) {
            const error = await response.text();
            throw new Error(error || 'Conversion failed');
        }

        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'output.xlsx';
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);

        status.textContent = 'Download started!';
        status.className = 'status success';
    } catch (err) {
        status.textContent = 'Error: ' + err.message;
        status.className = 'status error';
    } finally {
        btn.disabled = false;
        btn.textContent = 'Convert to Excel';
    }
});
