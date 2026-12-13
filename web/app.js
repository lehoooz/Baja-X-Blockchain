"use strict";

function aman(teks) {
  return String(teks)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function formatWaktu(detik) {
  const menit = Math.floor(detik / 60);
  const sisa = detik - menit * 60;
  return menit + "m " + sisa.toFixed(2).padStart(5, "0") + "s";
}

function formatTanggal(iso) {
  return new Date(iso).toLocaleString("id-ID");
}

function tampilEvent(e) {
  if (e.type === "speedrun") {
    return (
      "Speedrun " +
      aman(e.player) +
      " selesai dalam " +
      formatWaktu(e.duration_seconds)
    );
  }
  return aman(e.detail);
}

async function muat() {
  const data = await (await fetch("/api/blocks")).json();
  const papan = await (await fetch("/api/leaderboard")).json();

  const status = document.getElementById("status");
  status.className = "status " + (data.valid ? "ok" : "rusak");
  status.textContent = data.valid
    ? "RANTAI VALID, " + data.count + " blok"
    : "RANTAI RUSAK, data lama diubah";
  const banner = document.getElementById("banner");
  banner.className = "banner " + (data.valid ? "ok" : "rusak");
  banner.textContent = data.valid
    ? "Status rantai: VALID, " + data.count + " blok utuh"
    : "Peringatan: RANTAI RUSAK, data lama diubah dan terdeteksi";

  // Statistik samping
  const pemain = new Set();
  data.blocks.forEach(function (b) {
    if (b.event.player) pemain.add(b.event.player);
  });
  document.getElementById("stat-blok").textContent = data.count;
  document.getElementById("stat-run").textContent = papan.length;
  document.getElementById("stat-pemain").textContent = pemain.size;

  // Aktivitas terbaru, 5 blok terakhir
  let aktivitas = "";
  data.blocks
    .slice(-5)
    .reverse()
    .forEach(function (b) {
      aktivitas +=
        "<div class='aktivitas-item'><div class='isi'>" +
        tampilEvent(b.event) +
        "</div><div class='kapan'>Blok #" +
        b.index +
        ", " +
        formatTanggal(b.timestamp) +
        "</div></div>";
    });
  document.getElementById("aktivitas").innerHTML = aktivitas;

  // Tabel peringkat
  let tabel = "";
  if (papan.length === 0) {
    tabel =
      "<p class='kosong'>Belum ada catatan speedrun. Selesaikan level lalu tekan F di game.</p>";
  } else {
    tabel =
      "<table><thead><tr><th>#</th><th>Player</th><th>Time</th><th>Date</th><th>Block</th><th>Verified</th></tr></thead><tbody>";
    papan.forEach(function (r) {
      tabel +=
        "<tr" +
        (r.rank === 1 ? " class='pertama'" : "") +
        "><td>" +
        r.rank +
        "</td><td class='pemain'>" +
        aman(r.player) +
        "</td><td class='waktu-run'>" +
        formatWaktu(r.duration_seconds) +
        "</td><td>" +
        formatTanggal(r.recorded_at) +
        "</td><td>#" +
        r.block_index +
        "</td><td>" +
        (data.valid ? "Ya" : "Tidak") +
        "</td></tr>";
    });
    tabel += "</tbody></table>";
  }
  document.getElementById("peringkat").innerHTML = tabel;

  // Rantai blok
  let html = "";
  data.blocks.forEach(function (b, i) {
    if (i > 0) html += "<div class='panah'>&#8595;</div>";
    html +=
      "<div class='blok'><h3>Blok #" +
      b.index +
      "<span class='jenis'>" +
      aman(b.event.type) +
      "</span></h3>" +
      "<div class='data'>" +
      tampilEvent(b.event) +
      "</div>" +
      "<div class='hash'><span class='label'>waktu:</span> " +
      formatTanggal(b.timestamp) +
      "</div>" +
      "<div class='hash'><span class='label'>hash:</span> " +
      b.hash +
      "</div>" +
      "<div class='hash'><span class='label'>hash sebelumnya:</span> " +
      b.prev_hash +
      "</div>" +
      "<div class='hash'><span class='label'>nonce:</span> " +
      b.nonce +
      "</div></div>";
  });
  document.getElementById("rantai").innerHTML = html;
}

async function kirim(path, body) {
  await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: body ? JSON.stringify(body) : undefined,
  });
  muat();
}

document.getElementById("form-manual").addEventListener("submit", function (e) {
  e.preventDefault();
  const isi = document.getElementById("data").value.trim();
  if (!isi) return;
  document.getElementById("data").value = "";
  kirim("/api/events", { type: "manual", detail: isi });
});
document.getElementById("btn-validasi").addEventListener("click", muat);
document.getElementById("btn-rusak").addEventListener("click", function () {
  kirim("/api/demo/tamper");
});
document.getElementById("btn-reset").addEventListener("click", function () {
  kirim("/api/demo/reset");
});

muat();
setInterval(muat, 2000);
