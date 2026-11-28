// Code generated from Apple documentation for JavaScriptCore. DO NOT EDIT.

package javascriptcore

// C struct types

// JSClassDefinition - A structure that contains properties and callbacks that define a type of object.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/JavaScriptCore/JSClassDefinition
type JSClassDefinition struct {
	Version         int32             // The version of the class definition structure.
	Attributes      JSClassAttributes // A set of class attributes to give to the class.
	ClassName       *byte             // A null-terminated UTF-8 string that contains the class’s name.
	ParentClass     JSClassRef        // A JavaScript class to set as the class’s parent class.
	StaticValues    *JSStaticValue    // An array that contains the class’s statically declared value properties.
	StaticFunctions *JSStaticFunction // An array that contains the class’s statically declared function properties.
	// C: JSObjectInitializeCallback (void (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *))
	Initialize uintptr // The callback for creating the object.
	// C: JSObjectFinalizeCallback (void (*)(struct OpaqueJSValue *))
	Finalize uintptr // The callback for preparing the object for garbage collection.
	// C: JSObjectHasPropertyCallback (_Bool (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *))
	HasProperty uintptr // The callback for determining whether an object has a property.
	// C: JSObjectGetPropertyCallback (const struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *, const struct OpaqueJSValue **))
	GetProperty uintptr // The callback for getting a property’s value.
	// C: JSObjectSetPropertyCallback (_Bool (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *, const struct OpaqueJSValue *, const struct OpaqueJSValue **))
	SetProperty uintptr // The callback for setting a property’s value.
	// C: JSObjectDeletePropertyCallback (_Bool (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *, const struct OpaqueJSValue **))
	DeleteProperty uintptr // The callback for deleting a property.
	// C: JSObjectGetPropertyNamesCallback (void (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSPropertyNameAccumulator *))
	GetPropertyNames uintptr // The callback for collecting the names of an object’s properties.
	// C: JSObjectCallAsFunctionCallback (const struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSValue *, unsigned long, const struct OpaqueJSValue *const *, const struct OpaqueJSValue **))
	CallAsFunction uintptr // The callback for calling an object as a function.
	// C: JSObjectCallAsConstructorCallback (struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, unsigned long, const struct OpaqueJSValue *const *, const struct OpaqueJSValue **))
	CallAsConstructor uintptr // The callback for using an object as a constructor.
	// C: JSObjectHasInstanceCallback (_Bool (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, const struct OpaqueJSValue *, const struct OpaqueJSValue **))
	HasInstance uintptr // The callback for checking whether an object is an instance of a particular type.
	// C: JSObjectConvertToTypeCallback (const struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, JSType, const struct OpaqueJSValue **))
	ConvertToType uintptr // The callback for converting an object to a particular JavaScript type.

}

// JSStaticFunction - A statically declared function property.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/JavaScriptCore/JSStaticFunction
type JSStaticFunction struct {
	Name *byte // A null-terminated UTF-8 string that contains the property’s name.
	// C: JSObjectCallAsFunctionCallback (const struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSValue *, unsigned long, const struct OpaqueJSValue *const *, const struct OpaqueJSValue **))
	CallAsFunction uintptr              // A callback to invoke when calling the property as a function.
	Attributes     JSPropertyAttributes // A set of property attributes to give to the property.

}

// JSStaticValue - A statically declared value property.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/JavaScriptCore/JSStaticValue
type JSStaticValue struct {
	Name *byte // A null-terminated UTF-8 string that contains the property’s name.
	// C: JSObjectGetPropertyCallback (const struct OpaqueJSValue *(*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *, const struct OpaqueJSValue **))
	GetProperty uintptr // A callback to invoke when getting the property’s value.
	// C: JSObjectSetPropertyCallback (_Bool (*)(const struct OpaqueJSContext *, struct OpaqueJSValue *, struct OpaqueJSString *, const struct OpaqueJSValue *, const struct OpaqueJSValue **))
	SetProperty uintptr              // A callback to invoke when setting the property’s value.
	Attributes  JSPropertyAttributes // A set of property attributes to give to the property.

}
