// —──────────── CONFIG ────────────

// 1) Your Jenkins base URL (protocol + host[:port]):
const JENKINS_BASE = 'http://localhost:8080';

// 2) The exact name of your pipeline job in Jenkins:
const JOB_NAME = 'Cobrowse-Automation';

// 3) The remote trigger token you configured on that job:
const TOKEN = 'my-secret-token';

// 4) Jenkins username and API token (encoded in Basic Auth):
const AUTH_HEADER_VALUE = 'Basic ' + btoa('girvar:11bba846aa31371342159146a6f81ea44b');

// Build URL templates:
const BUILD_URL = `${JENKINS_BASE}/job/${JOB_NAME}/buildWithParameters`;
const CRUMB_URL = `${JENKINS_BASE}/crumbIssuer/api/json`;

// —────────── HELPER: fetch Jenkins crumb ──────────
async function fetchCrumb() {
    const res = await fetch(CRUMB_URL, {
        headers: { 'Authorization': AUTH_HEADER_VALUE }
    });
    if (!res.ok) throw new Error('Failed to get Jenkins crumb');
    const { crumb, crumbRequestField } = await res.json();
    return { crumb, crumbRequestField };
}

// —────────── HELPER: trigger job ──────────
async function triggerJenkins(params) {
    const display = document.getElementById('responseDisplay');
    display.textContent = 'Triggering Jenkins…';
    display.className = '';

    try {
        const { crumb, crumbRequestField } = await fetchCrumb();

        const qs = new URLSearchParams({ token: TOKEN, ...params }).toString();

        const res = await fetch(`${BUILD_URL}?${qs}`, {
            method: 'POST',
            headers: {
                'Authorization': AUTH_HEADER_VALUE,
                [crumbRequestField]: crumb
            }
        });

        if (res.ok) {
            display.className = 'success';
            display.textContent = `✅ Job queued successfully (HTTP ${res.status})`;
        } else {
            display.className = 'error';
            display.textContent = `❌ Trigger failed (HTTP ${res.status})`;
        }

    } catch (err) {
        display.className = 'error';
        display.textContent = `Error: ${err.message}`;
    }
}

// —──────── EVENT HANDLERS ────────
document.getElementById('setupPartnerBtn').addEventListener('click', () => {
    triggerJenkins({
        LICENSE_KEY: document.getElementById('setupLicenseKey').value,
        DOMAIN: document.getElementById('setupDomain').value,
        PARTNER_ID: document.getElementById('setupPartnerId').value,
        OPERATION: 'cobrowse-setup-for-partner',
    });
});

document.getElementById('updateLicenseBtn').addEventListener('click', () => {
    triggerJenkins({
        LICENSE_KEY: document.getElementById('updateLicenseKey').value,
        DOMAIN: document.getElementById('updateDomain').value,
        PARTNER_ID: '',
        OPERATION: 'cobrowse-update-license-key',
    });
});
