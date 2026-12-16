namespace ChatRoomDotnet.Services;

public enum ServiceErrorKind
{
    None,
    Validation,
    Conflict,
    NotFound
}

public readonly record struct ServiceResult<T>(T? Value, ServiceErrorKind ErrorKind, string Error)
{
    public bool Succeeded => ErrorKind == ServiceErrorKind.None;

    public static ServiceResult<T> Success(T value) => new(value, ServiceErrorKind.None, string.Empty);

    public static ServiceResult<T> Failure(ServiceErrorKind kind, string error) => new(default, kind, error);
}
