// Quartzite as a Windows app: a window around the program in bin\, which it starts and stops.
// Written for the C# 5 compiler that comes with every Windows, so building it needs nothing else.
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Net.Http;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

static class Program {
    [DllImport("user32.dll")] static extern bool SetProcessDpiAwarenessContext(IntPtr c);
    [DllImport("user32.dll")] static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr h, int how);

    [STAThread]
    static void Main(string[] args) {
        try { SetProcessDpiAwarenessContext((IntPtr)(-4)); } catch (EntryPointNotFoundException) { }
        bool first;
        var only = new Mutex(true, "Quartzite.app", out first);
        if (!first) { // it is open already, so that one comes to the front
            foreach (var p in Process.GetProcessesByName("Quartzite").Where(p => p.MainWindowHandle != IntPtr.Zero)) {
                ShowWindow(p.MainWindowHandle, 9);
                SetForegroundWindow(p.MainWindowHandle);
            }
            // unless it is just closing, for a restart: then this one takes over
            try { if (!only.WaitOne(args.Contains("--again") ? 15000 : 4000)) return; } catch (AbandonedMutexException) { }
        }
        Application.EnableVisualStyles();
        Application.SetCompatibleTextRenderingDefault(false);
        Application.Run(new App(args));
        GC.KeepAlive(only);
    }
}

sealed class App : Form {
    static readonly string Here = AppDomain.CurrentDomain.BaseDirectory;
    static readonly string Data = Path.Combine(Environment.GetEnvironmentVariable("LOCALAPPDATA"), "Quartzite");
    static readonly string Settings = Path.Combine(Data, "app.json"); // {"notes": "C:\\Users\\me\\Notes"}
    static readonly string Address = Environment.GetEnvironmentVariable("QUARTZITE_ADDR") ?? "127.0.0.1:5003";
    static readonly Uri Home = new Uri("http://" + Address + "/");
    static readonly Color Night = Color.FromArgb(7, 11, 26), Ink = Color.FromArgb(230, 237, 255), Dim = Color.FromArgb(158, 176, 217);

    readonly string[] args;
    readonly string mine = Version();
    readonly WebView2 web = new WebView2();
    readonly Panel bar = new Panel(), body = new Panel();
    readonly Label note = new Label();
    readonly Button notes, update;
    readonly HttpClient net = new HttpClient { Timeout = TimeSpan.FromSeconds(3) };
    readonly StringBuilder log = new StringBuilder(); // what the program said
    Process server;
    IntPtr job;
    bool again;

    public App(string[] a) {
        args = a;
        Text = "Quartzite";
        Icon = Icon.ExtractAssociatedIcon(Application.ExecutablePath);
        BackColor = Night; ForeColor = Ink; Font = new Font("Segoe UI", 10f); AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1200, 820); MinimumSize = new Size(420, 480); StartPosition = FormStartPosition.CenterScreen;

        notes = Pick("Notes folder\u2026", ChooseNotes); notes.Dock = DockStyle.Right;
        update = Pick("Restart to update", () => { again = true; Close(); }); update.Dock = DockStyle.Left; update.BackColor = Color.FromArgb(10, 110, 230); update.Visible = false;
        bar.Dock = DockStyle.Top; bar.Height = 38; bar.Padding = new Padding(6, 4, 6, 4); bar.Controls.Add(notes); bar.Controls.Add(update);
        web.Dock = DockStyle.Fill; web.DefaultBackgroundColor = Night;
        note.Dock = DockStyle.Fill; note.TextAlign = ContentAlignment.MiddleCenter; note.Font = new Font("Segoe UI", 13f); note.ForeColor = Dim;
        body.Dock = DockStyle.Fill; body.Controls.Add(note); body.Controls.Add(web); web.Visible = false;
        Controls.Add(body); Controls.Add(bar);

        var t = new System.Windows.Forms.Timer { Interval = 15000 };
        t.Tick += (s, e) => LookForUpdate(); t.Start();
        Activated += (s, e) => LookForUpdate();
        FormClosed += (s, e) => { StopServer(); if (again) Process.Start(Application.ExecutablePath, "--again"); };
        Load += async (s, e) => {
            try { await Open(); } catch (WebView2RuntimeNotFoundException) { Say("This needs Microsoft\u2019s WebView2, which this PC does not have.\nIt is free: go.microsoft.com/fwlink/p/?LinkId=2124703"); }
            catch (Exception x) { Say("The page could not be shown: " + x.Message); }
            if (args.Contains("--check")) await Check(args[Array.IndexOf(args, "--check") + 1]);
        };
    }

    static Button Pick(string text, Action go) {
        var b = new Button { Text = text, FlatStyle = FlatStyle.Flat, AutoSize = true, ForeColor = Ink, Cursor = Cursors.Hand, TabStop = false, Padding = new Padding(8, 0, 8, 0) };
        b.FlatAppearance.BorderSize = 0; b.FlatAppearance.MouseOverBackColor = Color.FromArgb(60, 70, 105); b.Click += (s, e) => go();
        return b;
    }
    void Say(string text) { note.Text = text ?? ""; note.Visible = text != null; web.Visible = text == null; }

    // ---- the page
    async Task Open() {
        var dark = 1; var c = Night.R | Night.G << 8 | Night.B << 16;
        DwmSetWindowAttribute(Handle, 20, ref dark, 4); DwmSetWindowAttribute(Handle, 35, ref c, 4);
        Say("Starting\u2026");
        await web.EnsureCoreWebView2Async(await CoreWebView2Environment.CreateAsync(null, Path.Combine(Data, "window")));
        var w = web.CoreWebView2;
        w.Settings.IsStatusBarEnabled = false;
        w.NewWindowRequested += (s, e) => { e.Handled = true; Out(e.Uri); };
        w.NavigationStarting += (s, e) => { if (!Ours(e.Uri) && !e.Uri.StartsWith("about:") && !e.Uri.StartsWith("blob:")) { e.Cancel = true; Out(e.Uri); } };
        await Start();
    }
    [DllImport("dwmapi.dll")] static extern int DwmSetWindowAttribute(IntPtr h, int what, ref int v, int size);
    static bool Ours(string url) { Uri u; return Uri.TryCreate(url, UriKind.Absolute, out u) && u.Scheme == Home.Scheme && u.Host == Home.Host && u.Port == Home.Port; }
    void Out(string url) { // another website opens in the browser
        Uri u; if (!Uri.TryCreate(url, UriKind.Absolute, out u)) return;
        if (Ours(url)) web.CoreWebView2.Navigate(url);
        else if (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto") Process.Start(new ProcessStartInfo(u.AbsoluteUri) { UseShellExecute = true });
    }

    // ---- the program
    async Task<bool> Answers() { try { return (await net.GetStringAsync(new Uri(Home, "api/health"))).Contains("\"version\""); } catch { return false; } }
    async Task Start() {
        var own = !await Answers(); // one may run already, started in a terminal
        if (own) {
            var folder = Notes();
            var i = new ProcessStartInfo(Path.Combine(Here, "bin", "quartzite.exe"), "-addr " + Address + (folder == "" ? "" : " -vault \"" + folder.TrimEnd('\\') + "\"")) { UseShellExecute = false, CreateNoWindow = true, RedirectStandardError = true };
            lock (log) log.Length = 0;
            server = Process.Start(i); Tie(server);
            server.ErrorDataReceived += (s, e) => { if (e.Data != null) lock (log) log.AppendLine(e.Data); }; server.BeginErrorReadLine();
            for (var n = 0; n < 150 && !server.HasExited && !await Answers(); n++) await Task.Delay(100);
            if (server.HasExited) { string why; lock (log) why = log.ToString().Trim(); Say("Quartzite did not start.\n" + why.Split('\n').Last()); return; }
        }
        notes.Visible = own; notes.Text = Notes() == "" ? "Notes folder\u2026" : "Notes: " + Path.GetFileName(Notes().TrimEnd('\\'));
        Say(null); web.CoreWebView2.Navigate(Home.AbsoluteUri);
    }
    void StopServer() { try { if (server != null && !server.HasExited) { server.Kill(); server.WaitForExit(3000); } } catch (InvalidOperationException) { } if (job != IntPtr.Zero) { CloseHandle(job); job = IntPtr.Zero; } }

    // Whatever happens to the app, the program it started ends with it.
    [DllImport("kernel32.dll")] static extern IntPtr CreateJobObject(IntPtr a, string n);
    [DllImport("kernel32.dll")] static extern bool SetInformationJobObject(IntPtr j, int kind, byte[] v, int size);
    [DllImport("kernel32.dll")] static extern bool AssignProcessToJobObject(IntPtr j, IntPtr p);
    [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
    void Tie(Process p) {
        job = CreateJobObject(IntPtr.Zero, null);
        var v = new byte[144]; v[17] = 0x20; // LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, 0x2000
        SetInformationJobObject(job, 9, v, v.Length); AssignProcessToJobObject(job, p.Handle);
    }

    // ---- the notes folder, which is only ever read
    static string Notes() {
        try { object v; return new JavaScriptSerializer().Deserialize<Dictionary<string, object>>(File.ReadAllText(Settings)).TryGetValue("notes", out v) && v is string ? (string)v : ""; }
        catch (IOException) { return ""; } catch (ArgumentException) { return ""; }
    }
    async void ChooseNotes() {
        var folder = Folder.Choose(Handle, Notes()); if (folder == null) return;
        var store = Path.Combine(Environment.GetEnvironmentVariable("USERPROFILE"), "quartzite-store") + "\\";
        if (store.StartsWith(folder.TrimEnd('\\') + "\\", StringComparison.OrdinalIgnoreCase) || (folder + "\\").StartsWith(store, StringComparison.OrdinalIgnoreCase)) {
            MessageBox.Show(this, "Quartzite keeps its own documents in " + store.TrimEnd('\\') + ", so your notes have to be in a folder apart from that.", "Quartzite"); return;
        }
        Directory.CreateDirectory(Data); File.WriteAllText(Settings, new JavaScriptSerializer().Serialize(new Dictionary<string, object> { { "notes", folder } }));
        notes.Enabled = false; Say("Reading your notes\u2026"); StopServer(); await Start(); notes.Enabled = true;
    }

    // ---- a newer version was put in place of this one (install.ps1)
    static string Version() { try { return File.ReadAllText(Path.Combine(Here, "version.txt")).Trim(); } catch (IOException) { return ""; } }
    void LookForUpdate() { var v = Version(); update.Visible = v != "" && v != mine; }

    // ---- --check out.png: writes down what it shows, saves a picture, and quits (scripts/test-windows.ps1)
    async Task Check(string to) {
        await Task.Delay(4000);
        var said = note.Visible ? "says: " + note.Text : await web.ExecuteScriptAsync("document.title + ' | ' + document.body.innerText");
        if (web.Visible) using (var f = File.Create(to)) await web.CoreWebView2.CapturePreviewAsync(CoreWebView2CapturePreviewImageFormat.Png, f);
        File.WriteAllText(to + ".txt", "button: " + notes.Text + "\r\n" + said); Close();
    }
}
