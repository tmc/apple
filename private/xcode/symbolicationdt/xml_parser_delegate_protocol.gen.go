// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// NSXMLParserDelegate protocol.
type NSXMLParserDelegate interface {
	objectivec.IObject

	// ParserDidEndElementNamespaceURIQualifiedName protocol.
	ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject)

	// ParserDidEndMappingPrefix protocol.
	ParserDidEndMappingPrefix(parser objectivec.IObject, prefix objectivec.IObject)

	// ParserDidStartElementNamespaceURIQualifiedNameAttributes protocol.
	ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject)

	// ParserDidStartMappingPrefixToURI protocol.
	ParserDidStartMappingPrefixToURI(parser objectivec.IObject, prefix objectivec.IObject, uri objectivec.IObject)

	// ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue protocol.
	ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue(parser objectivec.IObject, name objectivec.IObject, element objectivec.IObject, type_ objectivec.IObject, value objectivec.IObject)

	// ParserFoundCDATA protocol.
	ParserFoundCDATA(parser objectivec.IObject, cdata objectivec.IObject)

	// ParserFoundCharacters protocol.
	ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject)

	// ParserFoundComment protocol.
	ParserFoundComment(parser objectivec.IObject, comment objectivec.IObject)

	// ParserFoundElementDeclarationWithNameModel protocol.
	ParserFoundElementDeclarationWithNameModel(parser objectivec.IObject, name objectivec.IObject, model objectivec.IObject)

	// ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID protocol.
	ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)

	// ParserFoundIgnorableWhitespace protocol.
	ParserFoundIgnorableWhitespace(parser objectivec.IObject, whitespace objectivec.IObject)

	// ParserFoundInternalEntityDeclarationWithNameValue protocol.
	ParserFoundInternalEntityDeclarationWithNameValue(parser objectivec.IObject, name objectivec.IObject, value objectivec.IObject)

	// ParserFoundNotationDeclarationWithNamePublicIDSystemID protocol.
	ParserFoundNotationDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)

	// ParserFoundProcessingInstructionWithTargetData protocol.
	ParserFoundProcessingInstructionWithTargetData(parser objectivec.IObject, target objectivec.IObject, data objectivec.IObject)

	// ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName protocol.
	ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject, name2 objectivec.IObject)

	// ParserParseErrorOccurred protocol.
	ParserParseErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject)

	// ParserResolveExternalEntityNameSystemID protocol.
	ParserResolveExternalEntityNameSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject) objectivec.IObject

	// ParserValidationErrorOccurred protocol.
	ParserValidationErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject)

	// ParserDidEndDocument protocol.
	ParserDidEndDocument(document objectivec.IObject)

	// ParserDidStartDocument protocol.
	ParserDidStartDocument(document objectivec.IObject)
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

func (o NSXMLParserDelegateObject) ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didEndElement:namespaceURI:qualifiedName:"), parser, element, uri, name)
}
func (o NSXMLParserDelegateObject) ParserDidEndMappingPrefix(parser objectivec.IObject, prefix objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didEndMappingPrefix:"), parser, prefix)
}
func (o NSXMLParserDelegateObject) ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didStartElement:namespaceURI:qualifiedName:attributes:"), parser, element, uri, name, attributes)
}
func (o NSXMLParserDelegateObject) ParserDidStartMappingPrefixToURI(parser objectivec.IObject, prefix objectivec.IObject, uri objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:didStartMappingPrefix:toURI:"), parser, prefix, uri)
}
func (o NSXMLParserDelegateObject) ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue(parser objectivec.IObject, name objectivec.IObject, element objectivec.IObject, type_ objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundAttributeDeclarationWithName:forElement:type:defaultValue:"), parser, name, element, type_, value)
}
func (o NSXMLParserDelegateObject) ParserFoundCDATA(parser objectivec.IObject, cdata objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundCDATA:"), parser, cdata)
}
func (o NSXMLParserDelegateObject) ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundCharacters:"), parser, characters)
}
func (o NSXMLParserDelegateObject) ParserFoundComment(parser objectivec.IObject, comment objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundComment:"), parser, comment)
}
func (o NSXMLParserDelegateObject) ParserFoundElementDeclarationWithNameModel(parser objectivec.IObject, name objectivec.IObject, model objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundElementDeclarationWithName:model:"), parser, name, model)
}
func (o NSXMLParserDelegateObject) ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundExternalEntityDeclarationWithName:publicID:systemID:"), parser, name, id, id2)
}
func (o NSXMLParserDelegateObject) ParserFoundIgnorableWhitespace(parser objectivec.IObject, whitespace objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundIgnorableWhitespace:"), parser, whitespace)
}
func (o NSXMLParserDelegateObject) ParserFoundInternalEntityDeclarationWithNameValue(parser objectivec.IObject, name objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundInternalEntityDeclarationWithName:value:"), parser, name, value)
}
func (o NSXMLParserDelegateObject) ParserFoundNotationDeclarationWithNamePublicIDSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundNotationDeclarationWithName:publicID:systemID:"), parser, name, id, id2)
}
func (o NSXMLParserDelegateObject) ParserFoundProcessingInstructionWithTargetData(parser objectivec.IObject, target objectivec.IObject, data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundProcessingInstructionWithTarget:data:"), parser, target, data)
}
func (o NSXMLParserDelegateObject) ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject, name2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:foundUnparsedEntityDeclarationWithName:publicID:systemID:notationName:"), parser, name, id, id2, name2)
}
func (o NSXMLParserDelegateObject) ParserParseErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:parseErrorOccurred:"), parser, occurred)
}
func (o NSXMLParserDelegateObject) ParserResolveExternalEntityNameSystemID(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("parser:resolveExternalEntityName:systemID:"), parser, name, id)
	return objectivec.Object{ID: rv}
}
func (o NSXMLParserDelegateObject) ParserValidationErrorOccurred(parser objectivec.IObject, occurred objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parser:validationErrorOccurred:"), parser, occurred)
}
func (o NSXMLParserDelegateObject) ParserDidEndDocument(document objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parserDidEndDocument:"), document)
}
func (o NSXMLParserDelegateObject) ParserDidStartDocument(document objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("parserDidStartDocument:"), document)
}

// NSXMLParserDelegateConfig holds optional typed callbacks for [NSXMLParserDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type NSXMLParserDelegateConfig struct {

	// Other Methods
	ParserDidEndElementNamespaceURIQualifiedName                             func(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject)
	ParserDidEndMappingPrefix                                                func(parser objectivec.IObject, prefix objectivec.IObject)
	ParserDidStartElementNamespaceURIQualifiedNameAttributes                 func(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject)
	ParserDidStartMappingPrefixToURI                                         func(parser objectivec.IObject, prefix objectivec.IObject, uri objectivec.IObject)
	ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue        func(parser objectivec.IObject, name objectivec.IObject, element objectivec.IObject, type_ objectivec.IObject, value objectivec.IObject)
	ParserFoundCDATA                                                         func(parser objectivec.IObject, cdata objectivec.IObject)
	ParserFoundCharacters                                                    func(parser objectivec.IObject, characters objectivec.IObject)
	ParserFoundComment                                                       func(parser objectivec.IObject, comment objectivec.IObject)
	ParserFoundElementDeclarationWithNameModel                               func(parser objectivec.IObject, name objectivec.IObject, model objectivec.IObject)
	ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID             func(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)
	ParserFoundIgnorableWhitespace                                           func(parser objectivec.IObject, whitespace objectivec.IObject)
	ParserFoundInternalEntityDeclarationWithNameValue                        func(parser objectivec.IObject, name objectivec.IObject, value objectivec.IObject)
	ParserFoundNotationDeclarationWithNamePublicIDSystemID                   func(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject)
	ParserFoundProcessingInstructionWithTargetData                           func(parser objectivec.IObject, target objectivec.IObject, data objectivec.IObject)
	ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName func(parser objectivec.IObject, name objectivec.IObject, id objectivec.IObject, id2 objectivec.IObject, name2 objectivec.IObject)
	ParserParseErrorOccurred                                                 func(parser objectivec.IObject, occurred objectivec.IObject)
	ParserValidationErrorOccurred                                            func(parser objectivec.IObject, occurred objectivec.IObject)
	ParserDidEndDocument                                                     func(document objectivec.IObject)
	ParserDidStartDocument                                                   func(document objectivec.IObject)
}

// NewNSXMLParserDelegate creates an Objective-C object implementing the [NSXMLParserDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSXMLParserDelegateObject] satisfies the [NSXMLParserDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewNSXMLParserDelegate(config NSXMLParserDelegateConfig) NSXMLParserDelegateObject {
	instance, err := delegateClassNSXMLParserDelegate.New(&config, []bool{
		config.ParserDidEndElementNamespaceURIQualifiedName != nil,
		config.ParserDidEndMappingPrefix != nil,
		config.ParserDidStartElementNamespaceURIQualifiedNameAttributes != nil,
		config.ParserDidStartMappingPrefixToURI != nil,
		config.ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue != nil,
		config.ParserFoundCDATA != nil,
		config.ParserFoundCharacters != nil,
		config.ParserFoundComment != nil,
		config.ParserFoundElementDeclarationWithNameModel != nil,
		config.ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID != nil,
		config.ParserFoundIgnorableWhitespace != nil,
		config.ParserFoundInternalEntityDeclarationWithNameValue != nil,
		config.ParserFoundNotationDeclarationWithNamePublicIDSystemID != nil,
		config.ParserFoundProcessingInstructionWithTargetData != nil,
		config.ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName != nil,
		config.ParserParseErrorOccurred != nil,
		config.ParserValidationErrorOccurred != nil,
		config.ParserDidEndDocument != nil,
		config.ParserDidStartDocument != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSXMLParserDelegate: %v", err))
	}
	return NSXMLParserDelegateObjectFromID(instance)
}

// delegateClassNSXMLParserDelegate holds the Objective-C classes behind
// [NewNSXMLParserDelegate]. Its methods are shared by every object and find the
// object's [NSXMLParserDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSXMLParserDelegate = objc.NewDelegateClass("NSXMLParserDelegate",
	objc.DelegateMethod{
		Selector: "parser:didEndElement:namespaceURI:qualifiedName:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, elementID objc.ID, uriID objc.ID, nameID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidEndElementNamespaceURIQualifiedName == nil {
				return
			}
			fn := _delegateConfig.ParserDidEndElementNamespaceURIQualifiedName
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:didEndElement:namespaceURI:qualifiedName:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			element := objectivec.ObjectFromID(elementID)
			uri := objectivec.ObjectFromID(uriID)
			name := objectivec.ObjectFromID(nameID)
			fn(parser, element, uri, name)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:didEndMappingPrefix:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, prefixID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidEndMappingPrefix == nil {
				return
			}
			fn := _delegateConfig.ParserDidEndMappingPrefix
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:didEndMappingPrefix:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			prefix := objectivec.ObjectFromID(prefixID)
			fn(parser, prefix)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:didStartElement:namespaceURI:qualifiedName:attributes:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, elementID objc.ID, uriID objc.ID, nameID objc.ID, attributesID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidStartElementNamespaceURIQualifiedNameAttributes == nil {
				return
			}
			fn := _delegateConfig.ParserDidStartElementNamespaceURIQualifiedNameAttributes
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:didStartElement:namespaceURI:qualifiedName:attributes:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			element := objectivec.ObjectFromID(elementID)
			uri := objectivec.ObjectFromID(uriID)
			name := objectivec.ObjectFromID(nameID)
			attributes := objectivec.ObjectFromID(attributesID)
			fn(parser, element, uri, name, attributes)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:didStartMappingPrefix:toURI:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, prefixID objc.ID, uriID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidStartMappingPrefixToURI == nil {
				return
			}
			fn := _delegateConfig.ParserDidStartMappingPrefixToURI
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:didStartMappingPrefix:toURI:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			prefix := objectivec.ObjectFromID(prefixID)
			uri := objectivec.ObjectFromID(uriID)
			fn(parser, prefix, uri)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundAttributeDeclarationWithName:forElement:type:defaultValue:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, elementID objc.ID, type_ID objc.ID, valueID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue == nil {
				return
			}
			fn := _delegateConfig.ParserFoundAttributeDeclarationWithNameForElementTypeDefaultValue
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundAttributeDeclarationWithName:forElement:type:defaultValue:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			element := objectivec.ObjectFromID(elementID)
			type_ := objectivec.ObjectFromID(type_ID)
			value := objectivec.ObjectFromID(valueID)
			fn(parser, name, element, type_, value)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundCDATA:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, cdataID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundCDATA == nil {
				return
			}
			fn := _delegateConfig.ParserFoundCDATA
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundCDATA:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			cdata := objectivec.ObjectFromID(cdataID)
			fn(parser, cdata)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundCharacters:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, charactersID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundCharacters == nil {
				return
			}
			fn := _delegateConfig.ParserFoundCharacters
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundCharacters:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			characters := objectivec.ObjectFromID(charactersID)
			fn(parser, characters)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundComment:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, commentID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundComment == nil {
				return
			}
			fn := _delegateConfig.ParserFoundComment
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundComment:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			comment := objectivec.ObjectFromID(commentID)
			fn(parser, comment)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundElementDeclarationWithName:model:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, modelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundElementDeclarationWithNameModel == nil {
				return
			}
			fn := _delegateConfig.ParserFoundElementDeclarationWithNameModel
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundElementDeclarationWithName:model:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			model := objectivec.ObjectFromID(modelID)
			fn(parser, name, model)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundExternalEntityDeclarationWithName:publicID:systemID:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, idID objc.ID, id2ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID == nil {
				return
			}
			fn := _delegateConfig.ParserFoundExternalEntityDeclarationWithNamePublicIDSystemID
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundExternalEntityDeclarationWithName:publicID:systemID:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			id := objectivec.ObjectFromID(idID)
			id2 := objectivec.ObjectFromID(id2ID)
			fn(parser, name, id, id2)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundIgnorableWhitespace:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, whitespaceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundIgnorableWhitespace == nil {
				return
			}
			fn := _delegateConfig.ParserFoundIgnorableWhitespace
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundIgnorableWhitespace:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			whitespace := objectivec.ObjectFromID(whitespaceID)
			fn(parser, whitespace)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundInternalEntityDeclarationWithName:value:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, valueID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundInternalEntityDeclarationWithNameValue == nil {
				return
			}
			fn := _delegateConfig.ParserFoundInternalEntityDeclarationWithNameValue
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundInternalEntityDeclarationWithName:value:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			value := objectivec.ObjectFromID(valueID)
			fn(parser, name, value)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundNotationDeclarationWithName:publicID:systemID:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, idID objc.ID, id2ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundNotationDeclarationWithNamePublicIDSystemID == nil {
				return
			}
			fn := _delegateConfig.ParserFoundNotationDeclarationWithNamePublicIDSystemID
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundNotationDeclarationWithName:publicID:systemID:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			id := objectivec.ObjectFromID(idID)
			id2 := objectivec.ObjectFromID(id2ID)
			fn(parser, name, id, id2)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundProcessingInstructionWithTarget:data:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, targetID objc.ID, dataID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundProcessingInstructionWithTargetData == nil {
				return
			}
			fn := _delegateConfig.ParserFoundProcessingInstructionWithTargetData
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundProcessingInstructionWithTarget:data:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			target := objectivec.ObjectFromID(targetID)
			data := objectivec.ObjectFromID(dataID)
			fn(parser, target, data)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:foundUnparsedEntityDeclarationWithName:publicID:systemID:notationName:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, nameID objc.ID, idID objc.ID, id2ID objc.ID, name2ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName == nil {
				return
			}
			fn := _delegateConfig.ParserFoundUnparsedEntityDeclarationWithNamePublicIDSystemIDNotationName
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:foundUnparsedEntityDeclarationWithName:publicID:systemID:notationName:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			name := objectivec.ObjectFromID(nameID)
			id := objectivec.ObjectFromID(idID)
			id2 := objectivec.ObjectFromID(id2ID)
			name2 := objectivec.ObjectFromID(name2ID)
			fn(parser, name, id, id2, name2)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:parseErrorOccurred:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, occurredID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserParseErrorOccurred == nil {
				return
			}
			fn := _delegateConfig.ParserParseErrorOccurred
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:parseErrorOccurred:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			occurred := objectivec.ObjectFromID(occurredID)
			fn(parser, occurred)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parser:validationErrorOccurred:",
		Fn: func(self objc.ID, _cmd objc.SEL, parserID objc.ID, occurredID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserValidationErrorOccurred == nil {
				return
			}
			fn := _delegateConfig.ParserValidationErrorOccurred
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parser:validationErrorOccurred:")
				}
			}()
			parser := objectivec.ObjectFromID(parserID)
			occurred := objectivec.ObjectFromID(occurredID)
			fn(parser, occurred)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parserDidEndDocument:",
		Fn: func(self objc.ID, _cmd objc.SEL, documentID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidEndDocument == nil {
				return
			}
			fn := _delegateConfig.ParserDidEndDocument
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parserDidEndDocument:")
				}
			}()
			document := objectivec.ObjectFromID(documentID)
			fn(document)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "parserDidStartDocument:",
		Fn: func(self objc.ID, _cmd objc.SEL, documentID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXMLParserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ParserDidStartDocument == nil {
				return
			}
			fn := _delegateConfig.ParserDidStartDocument
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXMLParserDelegate", "parserDidStartDocument:")
				}
			}()
			document := objectivec.ObjectFromID(documentID)
			fn(document)
			_delegateDone = true
		},
	},
)
