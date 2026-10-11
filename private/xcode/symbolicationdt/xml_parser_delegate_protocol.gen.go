// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSXMLParserDelegate protocol.
type NSXMLParserDelegate interface {
	objectivec.IObject

	// ParserDidStartDocument protocol.
	ParserDidStartDocument(document objectivec.IObject)

	// ParserDidEndDocument protocol.
	ParserDidEndDocument(document objectivec.IObject)

	// ParserFoundNotationDeclarationWithNamePublicIDSystemID protocol.
	ParserFoundNotationDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)

	// ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName protocol.
	ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject, name2 objectivec.IObject)

	// ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue protocol.
	ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue(parser objectivec.IObject, name objectivec.IObject, element objectivec.IObject, type_ objectivec.IObject, value objectivec.IObject)

	// ParserFoundElementDeclarationWithNameModel protocol.
	ParserFoundElementDeclarationWithNameModel(parser objectivec.IObject, name objectivec.IObject, model objectivec.IObject)

	// ParserFoundInternalEntityDeclarationWithNameValue protocol.
	ParserFoundInternalEntityDeclarationWithNameValue(parser objectivec.IObject, name objectivec.IObject, value objectivec.IObject)

	// ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID protocol.
	ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)

	// ParserDidStartElementNamespaceURIQualifiedNameAttributes protocol.
	ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject)

	// ParserDidEndElementNamespaceURIQualifiedName protocol.
	ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject)

	// ParserDidStartMappingPrefixToURI protocol.
	ParserDidStartMappingPrefixToURI(parser objectivec.IObject, prefix objectivec.IObject, uri objectivec.IObject)

	// ParserDidEndMappingPrefix protocol.
	ParserDidEndMappingPrefix(parser objectivec.IObject, prefix objectivec.IObject)

	// ParserFoundCharacters protocol.
	ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject)

	// ParserFoundIgnorableWhitespace protocol.
	ParserFoundIgnorableWhitespace(parser objectivec.IObject, whitespace objectivec.IObject)

	// ParserFoundProcessingInstructionWithTargetData protocol.
	ParserFoundProcessingInstructionWithTargetData(parser objectivec.IObject, target objectivec.IObject, data objectivec.IObject)

	// ParserFoundComment protocol.
	ParserFoundComment(parser objectivec.IObject, comment objectivec.IObject)

	// ParserFoundCDATA protocol.
	ParserFoundCDATA(parser objectivec.IObject, cdata objectivec.IObject)

	// ParserResolveExternalEntityNameSystemID protocol.
	ParserResolveExternalEntityNameSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject) objectivec.IObject

	// ParserParseErrorOccurred protocol.
	ParserParseErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject)

	// ParserValidationErrorOccurred protocol.
	ParserValidationErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject)
}

// NSXMLParserDelegateObject wraps an existing Objective-C object that conforms to the NSXMLParserDelegate protocol.
type NSXMLParserDelegateObject struct {
	objectivec.Object
}

func (o NSXMLParserDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSXMLParserDelegateObjectFromID constructs a [NSXMLParserDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSXMLParserDelegateObjectFromID(id objc.ID) NSXMLParserDelegateObject {
	return NSXMLParserDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSXMLParserDelegateObject) ParserDidStartDocument(document objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parserDidStartDocument:"), document)
}
func (o NSXMLParserDelegateObject) ParserDidEndDocument(document objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parserDidEndDocument:"), document)
}
func (o NSXMLParserDelegateObject) ParserFoundNotationDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundNotationDeclarationWithName:publicID:systemID:"), parser, name, id, id2)
}
func (o NSXMLParserDelegateObject) ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject, name2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundUnparsedEntityDeclarationWithName:publicID:systemID:notationName:"), parser, name, id, id2, name2)
}
func (o NSXMLParserDelegateObject) ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue(parser objectivec.IObject, name objectivec.IObject, element objectivec.IObject, type_ objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundAttributeDeclarationWithName:forElement:type:defaultValue:"), parser, name, element, type_, value)
}
func (o NSXMLParserDelegateObject) ParserFoundElementDeclarationWithNameModel(parser objectivec.IObject, name objectivec.IObject, model objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundElementDeclarationWithName:model:"), parser, name, model)
}
func (o NSXMLParserDelegateObject) ParserFoundInternalEntityDeclarationWithNameValue(parser objectivec.IObject, name objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundInternalEntityDeclarationWithName:value:"), parser, name, value)
}
func (o NSXMLParserDelegateObject) ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundExternalEntityDeclarationWithName:publicID:systemID:"), parser, name, id, id2)
}
func (o NSXMLParserDelegateObject) ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didStartElement:namespaceURI:qualifiedName:attributes:"), parser, element, uri, name, attributes)
}
func (o NSXMLParserDelegateObject) ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didEndElement:namespaceURI:qualifiedName:"), parser, element, uri, name)
}
func (o NSXMLParserDelegateObject) ParserDidStartMappingPrefixToURI(parser objectivec.IObject, prefix objectivec.IObject, uri objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didStartMappingPrefix:toURI:"), parser, prefix, uri)
}
func (o NSXMLParserDelegateObject) ParserDidEndMappingPrefix(parser objectivec.IObject, prefix objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didEndMappingPrefix:"), parser, prefix)
}
func (o NSXMLParserDelegateObject) ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundCharacters:"), parser, characters)
}
func (o NSXMLParserDelegateObject) ParserFoundIgnorableWhitespace(parser objectivec.IObject, whitespace objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundIgnorableWhitespace:"), parser, whitespace)
}
func (o NSXMLParserDelegateObject) ParserFoundProcessingInstructionWithTargetData(parser objectivec.IObject, target objectivec.IObject, data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundProcessingInstructionWithTarget:data:"), parser, target, data)
}
func (o NSXMLParserDelegateObject) ParserFoundComment(parser objectivec.IObject, comment objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundComment:"), parser, comment)
}
func (o NSXMLParserDelegateObject) ParserFoundCDATA(parser objectivec.IObject, cdata objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundCDATA:"), parser, cdata)
}
func (o NSXMLParserDelegateObject) ParserResolveExternalEntityNameSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("parser:resolveExternalEntityName:systemID:"), parser, name, id)
	return objectivec.Object{ID: rv}
}
func (o NSXMLParserDelegateObject) ParserParseErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:parseErrorOccurred:"), parser, occurred)
}
func (o NSXMLParserDelegateObject) ParserValidationErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:validationErrorOccurred:"), parser, occurred)
}
