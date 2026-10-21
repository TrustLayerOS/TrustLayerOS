import { request as httpRequest } from "node:http";
import { request as httpsRequest } from "node:https";
import { NextRequest, NextResponse } from "next/server";

const HOP_BY_HOP = new Set([
  "connection",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailers",
  "transfer-encoding",
  "upgrade",
  "host",
  "content-length",
]);

function targetURL(base: string, prefix: string, path: string[], search: string) {
  const root = base.replace(/\/$/, "");
  const joined = path.map((segment) => encodeURIComponent(segment)).join("/");
  return `${root}${prefix}/${joined}${search}`;
}

function nodeRequest(
  url: string,
  method: string,
  headers: Headers,
  body: Buffer
): Promise<{ status: number; headers: Headers; body: Buffer }> {
  const target = new URL(url);
  const request = target.protocol === "https:" ? httpsRequest : httpRequest;
  const headerList: Record<string, string> = {};
  headers.forEach((value, key) => {
    headerList[key] = value;
  });
  if (body.length > 0) headerList["content-length"] = String(body.length);

  return new Promise((resolve, reject) => {
    const req = request(
      {
        protocol: target.protocol,
        hostname: target.hostname,
        port: target.port,
        path: `${target.pathname}${target.search}`,
        method,
        headers: headerList,
      },
      (res) => {
        const chunks: Buffer[] = [];
        res.on("data", (chunk) => chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk)));
        res.on("end", () => {
          const out = new Headers();
          for (const [key, value] of Object.entries(res.headers)) {
            if (value == null || HOP_BY_HOP.has(key.toLowerCase())) continue;
            if (Array.isArray(value)) value.forEach((item) => out.append(key, item));
            else out.set(key, value);
          }
          resolve({
            status: res.statusCode ?? 502,
            headers: out,
            body: Buffer.concat(chunks),
          });
        });
      }
    );
    req.on("error", reject);
    if (body.length > 0) req.write(body);
    req.end();
  });
}

export async function proxyUpstream(
  req: NextRequest,
  envName: string,
  fallback: string,
  prefix: string,
  path: string[]
) {
  const base = process.env[envName] || fallback;
  const url = targetURL(base, prefix, path, req.nextUrl.search);
  const headers = new Headers();
  req.headers.forEach((value, key) => {
    if (!HOP_BY_HOP.has(key.toLowerCase())) headers.set(key, value);
  });

  const hasBody = req.method !== "GET" && req.method !== "HEAD";
  try {
    const body = hasBody ? Buffer.from(await req.arrayBuffer()) : Buffer.alloc(0);
    const upstream = await nodeRequest(url, req.method, headers, body);
    return new NextResponse(upstream.body, {
      status: upstream.status,
      headers: upstream.headers,
    });
  } catch (err) {
    const detail = err instanceof Error ? err.message : "upstream unreachable";
    return NextResponse.json(
      {
        error: "upstream_unreachable",
        message: `TrustLayer upstream unreachable at ${base}: ${detail}`,
      },
      { status: 502 }
    );
  }
}
