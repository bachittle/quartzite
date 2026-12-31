// The window Windows itself has for choosing a folder. .NET Framework only offers the old tree, so this asks the shell.
using System;
using System.Runtime.InteropServices;

static class Folder {
    // The chosen folder, or null when it was cancelled.
    public static string Choose(IntPtr owner, string from) {
        var d = (IFileDialog)new FileOpenDialog();
        try {
            uint o; d.GetOptions(out o); d.SetOptions(o | 0x20 | 0x40 | 0x800); // folders, real ones, that exist
            d.SetTitle("Choose your notes folder"); d.SetOkButtonLabel("Choose");
            IShellItem at; var kind = typeof(IShellItem).GUID; if (!string.IsNullOrEmpty(from) && SHCreateItemFromParsingName(from, IntPtr.Zero, ref kind, out at) == 0) d.SetFolder(at);
            if (d.Show(owner) != 0) return null;
            IShellItem got; string path; d.GetResult(out got); got.GetDisplayName(0x80058000, out path); return path; // as a path of the file system
        } finally { Marshal.FinalReleaseComObject(d); }
    }
    [DllImport("shell32.dll", CharSet = CharSet.Unicode)] static extern int SHCreateItemFromParsingName(string path, IntPtr context, ref Guid kind, out IShellItem item);
    [ComImport, Guid("DC1C5A9C-E88A-4dde-A5A1-60F82A20AEF7")] class FileOpenDialog { }
    [ComImport, Guid("43826d1e-e718-42ee-bc55-a1e261c37bfe"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)] interface IShellItem {
        void BindToHandler(); void GetParent(); void GetDisplayName(uint how, [MarshalAs(UnmanagedType.LPWStr)] out string name);
    }
    [ComImport, Guid("42f85136-db7e-439c-85f1-e4075d135fc8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)] interface IFileDialog { // in the order of the table; what is not used has no arguments here
        [PreserveSig] int Show(IntPtr owner); void SetFileTypes(); void SetFileTypeIndex(); void GetFileTypeIndex(); void Advise(); void Unadvise(); void SetOptions(uint o); void GetOptions(out uint o);
        void SetDefaultFolder(IShellItem i); void SetFolder(IShellItem i); void GetFolder(out IShellItem i); void GetCurrentSelection(out IShellItem i); void SetFileName([MarshalAs(UnmanagedType.LPWStr)] string n); void GetFileName();
        void SetTitle([MarshalAs(UnmanagedType.LPWStr)] string t); void SetOkButtonLabel([MarshalAs(UnmanagedType.LPWStr)] string t); void SetFileNameLabel(); void GetResult(out IShellItem i);
    }
}
