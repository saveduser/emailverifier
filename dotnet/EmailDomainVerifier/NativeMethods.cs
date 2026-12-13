using System.Reflection;
using System.Runtime.InteropServices;

namespace EmailDomainVerifier;

internal static class NativeMethods
{
    private const string LibraryName = "libverifier";

    static NativeMethods()
    {
        NativeLibrary.SetDllImportResolver(typeof(NativeMethods).Assembly, ResolveLibrary);
    }

    private static IntPtr ResolveLibrary(string libraryName, Assembly assembly, DllImportSearchPath? searchPath)
    {
        if (!string.Equals(libraryName, LibraryName, StringComparison.Ordinal))
        {
            return IntPtr.Zero;
        }

        // First let .NET's standard NuGet runtimes/<rid>/native resolution handle it.
        if (NativeLibrary.TryLoad(libraryName, assembly, searchPath, out var defaultHandle))
        {
            return defaultHandle;
        }

        var (osName, ext) = OperatingSystem.IsWindows()
            ? ("windows", "dll")
            : OperatingSystem.IsMacOS()
                ? ("darwin", "dylib")
                : ("linux", "so");

        var archName = RuntimeInformation.ProcessArchitecture switch
        {
            Architecture.X64 => "x64",
            Architecture.Arm64 => "arm64",
            _ => RuntimeInformation.ProcessArchitecture.ToString().ToLowerInvariant(),
        };

        var baseDir = AppContext.BaseDirectory;
        var candidates = new[]
        {
            Path.Combine(baseDir, $"libverifier-{osName}-{archName}.{ext}"),
            Path.Combine(baseDir, "bin", $"libverifier-{osName}-{archName}.{ext}"),
            Path.Combine(baseDir, $"libverifier.{ext}"),
        };

        foreach (var candidate in candidates)
        {
            if (File.Exists(candidate) && NativeLibrary.TryLoad(candidate, out var handle))
            {
                return handle;
            }
        }

        return IntPtr.Zero;
    }

    [DllImport(LibraryName, CallingConvention = CallingConvention.Cdecl, EntryPoint = "Verify")]
    internal static extern int Verify([MarshalAs(UnmanagedType.LPUTF8Str)] string email);

    [DllImport(LibraryName, CallingConvention = CallingConvention.Cdecl, EntryPoint = "VerifyBatch")]
    internal static extern IntPtr VerifyBatch([MarshalAs(UnmanagedType.LPUTF8Str)] string jsonEmails);

    [DllImport(LibraryName, CallingConvention = CallingConvention.Cdecl, EntryPoint = "VerifyBatchWithOptions")]
    internal static extern IntPtr VerifyBatchWithOptions(
        [MarshalAs(UnmanagedType.LPUTF8Str)] string jsonEmails,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string jsonOptions);

    [DllImport(LibraryName, CallingConvention = CallingConvention.Cdecl, EntryPoint = "FreeCString")]
    internal static extern void FreeCString(IntPtr ptr);
}
