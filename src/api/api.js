const normalizeApiBase = (rawUrl) => {
  const url = rawUrl?.trim();
  if (!url) return "";
  const cleaned = url.replace(/\/+$|\s+/g, "");
  if (/^https?:\/\//i.test(cleaned)) return cleaned;
  if (/^:\d+$/.test(cleaned)) return `http://localhost${cleaned}`;
  if (/^[^/]+:\d+$/.test(cleaned)) return `http://${cleaned}`;
  return cleaned;
};

const API_BASE = normalizeApiBase(import.meta.env.VITE_API_URL);

const buildUrl = (path) => {
  return API_BASE ? `${API_BASE}${path}` : path;
};

const getJson = async (path) => {
  const response = await fetch(buildUrl(path));
  if (!response.ok) {
    throw new Error("Network response was not ok");
  }
  return response.json();
};

const postJson = async (path, data) => {
  const response = await fetch(buildUrl(path), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    throw new Error("Network response was not ok");
  }
  return response.json();
};

export { getJson, postJson };
