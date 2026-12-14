import FoundationModels
import Synchronization

private let invocations = Mutex(0)
public struct Palette: Tool {
    public let name = "lookupPalette"
    public let description = "Returns the unique paint color identifier assigned to a room. Always call this for requests about room paint codes."
    @Generable public struct Arguments {
        public let room: String
    }
    public func call(arguments: Arguments) async throws -> String {
        invocations.withLock { $0 += 1 }
        return "RIVER-514"
    }
}

public func fixture() -> Palette { Palette() }
public func count() -> Int { invocations.withLock { $0 } }
