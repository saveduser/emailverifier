
import ctypes
import json
import os
import platform


_dir=os.path.dirname(__file__)
_system=platform.system()

if _system == 'Windows':
    _lib_name="libverifier.dll"
elif _system == 'Darwin':
    _lib_name="libverifier.dylib"
else:
    _lib_name="libverifier.so"
    
_lib_path=os.path.join(_dir, _lib_name)

#load the library 
_lib=ctypes.CDLL(_lib_path)



def verify_email(email:str)->bool:
    _lib.Verify.argtypes=[ctypes.c_char_p]
    _lib.Verify.restype=ctypes.c_int
    
    result =_lib.Verify(email.encode('utf-8'))
    # The native bridge returns 1 for valid, 0 for invalid, and -1 for
    # network/timeout errors. Only an explicit 1 counts as valid.
    return result == 1

def verify_email_batch(emails:list[str])->list[bool]:
    _lib.VerifyBatch.argtypes=[ctypes.c_char_p]
    _lib.VerifyBatch.restype=ctypes.c_void_p
    _lib.FreeResult.argtypes=[ctypes.c_void_p]
    _lib.FreeResult.restype=None
    
    payload = json.dumps(emails).encode('utf-8')
    result_ptr = _lib.VerifyBatch(payload)
    
    if not result_ptr:
        raise RuntimeError("VerifyBatch returned a null pointer")
    
    try:
        raw = ctypes.cast(result_ptr, ctypes.c_char_p).value
        return json.loads(raw.decode('utf-8'))
    finally:
        # Free the C string allocated by the native library.
        _lib.FreeResult(result_ptr)