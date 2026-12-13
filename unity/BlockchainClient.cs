using System.Collections;
using System.Text;
using UnityEngine;
using UnityEngine.Networking;

// Tempel script ini ke object MqttTest di scene Level1.
// Node blockchain harus jalan duluan: go run ./cmd/server
public class BlockchainClient : MonoBehaviour
{
    [Header("Node Blockchain")]
    public string alamatNode = "http://localhost:8080";
    public string namaPemain = "Pemain 1";

    float waktuMulai;
    bool speedrunSelesai;
    string statusRantai = "blockchain: belum dicek";

    void Start()
    {
        waktuMulai = Time.time;
        KirimKejadian("level_enter", namaPemain + " masuk Level1", 0f);
        StartCoroutine(CekStatusRutin());
        SambungKeBos();
    }

    void Update()
    {
        if (Input.GetKeyDown(KeyCode.K))
        {
            KirimKejadian("skin", namaPemain + " mendapat skin Api Baja-X dari peti harta", 0f);
        }

        if (Input.GetKeyDown(KeyCode.F) && !speedrunSelesai)
        {
            speedrunSelesai = true;
            float durasi = Time.time - waktuMulai;
            KirimKejadian("speedrun", "Speedrun " + namaPemain + " selesai", durasi);
            Debug.Log("Speedrun tercatat: " + durasi.ToString("F2") + " detik");
        }
    }

    void SambungKeBos()
    {
        Health[] semua = FindObjectsByType<Health>(FindObjectsSortMode.None);
        foreach (Health h in semua)
        {
            if (h.MaxHealth >= 30)
            {
                h.OnDeath += delegate
                {
                    KirimKejadian("boss_defeated", namaPemain + " mengalahkan bos, skin Api diberikan", 0f);
                };
            }
        }
    }

    void KirimKejadian(string jenis, string detail, float durasiDetik)
    {
        StartCoroutine(Kirim(jenis, detail, durasiDetik));
    }

    IEnumerator Kirim(string jenis, string detail, float durasiDetik)
    {
        string json = "{\"type\":\"" + jenis + "\",\"player\":\"" + namaPemain
            + "\",\"detail\":\"" + detail + "\",\"duration_seconds\":"
            + durasiDetik.ToString("F2", System.Globalization.CultureInfo.InvariantCulture) + "}";
        byte[] isi = Encoding.UTF8.GetBytes(json);

        using (UnityWebRequest req = new UnityWebRequest(alamatNode + "/api/events", "POST"))
        {
            req.uploadHandler = new UploadHandlerRaw(isi);
            req.downloadHandler = new DownloadHandlerBuffer();
            req.SetRequestHeader("Content-Type", "application/json");
            yield return req.SendWebRequest();

            if (req.result == UnityWebRequest.Result.Success)
            {
                Debug.Log("Blockchain: blok " + jenis + " tercatat");
            }
            else
            {
                Debug.LogWarning("Blockchain: gagal kirim " + jenis + ", node jalan tidak? " + req.error);
            }
        }
    }

    IEnumerator CekStatusRutin()
    {
        while (true)
        {
            using (UnityWebRequest req = UnityWebRequest.Get(alamatNode + "/api/blocks"))
            {
                yield return req.SendWebRequest();
                if (req.result == UnityWebRequest.Result.Success)
                {
                    statusRantai = req.downloadHandler.text.Contains("\"valid\":true")
                        ? "blockchain: rantai valid"
                        : "blockchain: RANTAI RUSAK";
                }
                else
                {
                    statusRantai = "blockchain: node tidak terhubung";
                }
            }
            yield return new WaitForSeconds(3f);
        }
    }

    void OnGUI()
    {
        float durasi = speedrunSelesai ? 0f : Time.time - waktuMulai;
        string timer = speedrunSelesai ? "speedrun selesai" : "timer: " + durasi.ToString("F2") + " detik, tekan F saat finish";
        GUI.Label(new Rect(10, Screen.height - 50, 500, 22), timer);
        GUI.Label(new Rect(10, Screen.height - 28, 500, 22), statusRantai);
    }
}
