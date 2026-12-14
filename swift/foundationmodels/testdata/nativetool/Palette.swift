import FoundationModels

public struct Palette: Tool {
    let run: @Sendable (String) async throws -> String
    public let name = "lookupPalette"
    public let description = "Returns the unique paint color identifier assigned to a room. Always call this for requests about room paint codes."
    @Generable public struct Arguments {
        public let room: String
    }
    public func call(arguments: Arguments) async throws -> String {
        try await run(arguments.generatedContent.jsonString)
    }
}

public func fixture(_ run: @escaping @Sendable (String) async throws -> String) -> Palette {
    Palette(run: run)
}
