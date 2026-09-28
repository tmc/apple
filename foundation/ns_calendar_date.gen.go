// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSCalendarDate] class.
var (
	_NSCalendarDateClass     NSCalendarDateClass
	_NSCalendarDateClassOnce sync.Once
)

func getNSCalendarDateClass() NSCalendarDateClass {
	_NSCalendarDateClassOnce.Do(func() {
		_NSCalendarDateClass = NSCalendarDateClass{class: objc.GetClass("NSCalendarDate")}
	})
	return _NSCalendarDateClass
}

// GetNSCalendarDateClass returns the class object for NSCalendarDate.
func GetNSCalendarDateClass() NSCalendarDateClass {
	return getNSCalendarDateClass()
}

type NSCalendarDateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSCalendarDateClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSCalendarDateClass) Alloc() NSCalendarDate {
	rv := objc.Send[NSCalendarDate](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A specialized date object with embedded calendar information.
//
// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate
type NSCalendarDate struct {
	NSDate
}

// NSCalendarDateFromID constructs a [NSCalendarDate] from an objc.ID.
//
// A specialized date object with embedded calendar information.
func NSCalendarDateFromID(id objc.ID) NSCalendarDate {
	return NSCalendarDate{NSDate: NSDateFromID(id)}
}

// Ensure NSCalendarDate implements INSCalendarDate.
var _ INSCalendarDate = NSCalendarDate{}

// An interface definition for the [NSCalendarDate] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate
type INSCalendarDate interface {
	INSDate
}

// Init initializes the instance.
func (c NSCalendarDate) Init() NSCalendarDate {
	rv := objc.Send[NSCalendarDate](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSCalendarDate) Autorelease() NSCalendarDate {
	rv := objc.Send[NSCalendarDate](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSCalendarDate creates a new NSCalendarDate instance.
func NewNSCalendarDate() NSCalendarDate {
	class := getNSCalendarDateClass()
	rv := objc.Send[NSCalendarDate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSCalendarDate] instead.
//
//go:fix inline
func NewCalendarDate() NSCalendarDate {
	return NewNSCalendarDate()
}

// Returns a date object initialized from data in the given unarchiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSDate/init(coder:)
func NewNSCalendarDateWithCoder(coder INSCoder) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithCoder] instead.
//
//go:fix inline
func NewCalendarDateWithCoder(coder INSCoder) NSCalendarDate {
	return NewNSCalendarDateWithCoder(coder)
}

// See: https://developer.apple.com/documentation/Foundation/NSDate/init(SRAbsoluteTime:)-886t8
func NewNSCalendarDateWithSRAbsoluteTime(time corefoundation.CFTimeInterval) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSRAbsoluteTime:"), time)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithSRAbsoluteTime] instead.
//
//go:fix inline
func NewCalendarDateWithSRAbsoluteTime(time corefoundation.CFTimeInterval) NSCalendarDate {
	return NewNSCalendarDateWithSRAbsoluteTime(time)
}

// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate/initWithString:
func NewNSCalendarDateWithString(description string) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithString:"), objc.String(description))
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithString] instead.
//
//go:fix inline
func NewCalendarDateWithString(description string) NSCalendarDate {
	return NewNSCalendarDateWithString(description)
}

// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate/initWithString:calendarFormat:
func NewNSCalendarDateWithStringCalendarFormat(description string, format string) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithString:calendarFormat:"), objc.String(description), objc.String(format))
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithStringCalendarFormat] instead.
//
//go:fix inline
func NewCalendarDateWithStringCalendarFormat(description string, format string) NSCalendarDate {
	return NewNSCalendarDateWithStringCalendarFormat(description, format)
}

// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate/initWithString:calendarFormat:locale:
func NewNSCalendarDateWithStringCalendarFormatLocale(description string, format string, locale objectivec.IObject) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithString:calendarFormat:locale:"), objc.String(description), objc.String(format), locale)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithStringCalendarFormatLocale] instead.
//
//go:fix inline
func NewCalendarDateWithStringCalendarFormatLocale(description string, format string, locale objectivec.IObject) NSCalendarDate {
	return NewNSCalendarDateWithStringCalendarFormatLocale(description, format, locale)
}

// Returns a date object initialized relative to 00:00:00 UTC on 1 January
// 1970 by a given number of seconds.
//
// secs: The number of seconds from the reference date (00:00:00 UTC on 1 January
// 1970) for the new date. Use a negative argument to specify a date and time
// before the reference date.
//
// # Return Value
//
// An [NSDate] object set to `seconds` seconds from the reference date.
//
// # Discussion
//
// This method is useful for creating [NSDate] objects from time_t values
// returned by BSD system functions.
//
// See: https://developer.apple.com/documentation/Foundation/NSDate/init(timeIntervalSince1970:)
func NewNSCalendarDateWithTimeIntervalSince1970(secs float64) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTimeIntervalSince1970:"), secs)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithTimeIntervalSince1970] instead.
//
//go:fix inline
func NewCalendarDateWithTimeIntervalSince1970(secs float64) NSCalendarDate {
	return NewNSCalendarDateWithTimeIntervalSince1970(secs)
}

// See: https://developer.apple.com/documentation/Foundation/NSDate/init(timeInterval:since:)
func NewNSCalendarDateWithTimeIntervalSinceDate(secsToBeAdded float64, date INSDate) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTimeInterval:sinceDate:"), secsToBeAdded, date)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithTimeIntervalSinceDate] instead.
//
//go:fix inline
func NewCalendarDateWithTimeIntervalSinceDate(secsToBeAdded float64, date INSDate) NSCalendarDate {
	return NewNSCalendarDateWithTimeIntervalSinceDate(secsToBeAdded, date)
}

// Returns a date object initialized relative to the current date and time by
// a given number of seconds.
//
// secs: The number of seconds from relative to the current date and time to which
// the receiver should be initialized. A negative value means the returned
// object will represent a date in the past.
//
// # Return Value
//
// An [NSDate] object initialized relative to the current date and time by
// `secs` seconds.
//
// See: https://developer.apple.com/documentation/Foundation/NSDate/init(timeIntervalSinceNow:)
func NewNSCalendarDateWithTimeIntervalSinceNow(secs float64) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTimeIntervalSinceNow:"), secs)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithTimeIntervalSinceNow] instead.
//
//go:fix inline
func NewCalendarDateWithTimeIntervalSinceNow(secs float64) NSCalendarDate {
	return NewNSCalendarDateWithTimeIntervalSinceNow(secs)
}

// Returns a date object initialized relative to 00:00:00 UTC on 1 January
// 2001 by a given number of seconds.
//
// ti: The number of seconds to add to the reference date (00:00:00 UTC on 1
// January 2001). A negative value means the receiver will be earlier than the
// reference date.
//
// # Return Value
//
// An [NSDate] object initialized relative to the absolute reference date by
// `ti` seconds.
//
// # Discussion
//
// This method is a designated initializer for the [NSDate] class and is
// declared primarily for the use of subclasses of [NSDate]. When you subclass
// [NSDate] to create a concrete date class, you must override this method.
//
// See: https://developer.apple.com/documentation/Foundation/NSDate/init(timeIntervalSinceReferenceDate:)
func NewNSCalendarDateWithTimeIntervalSinceReferenceDate(ti float64) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTimeIntervalSinceReferenceDate:"), ti)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithTimeIntervalSinceReferenceDate] instead.
//
//go:fix inline
func NewCalendarDateWithTimeIntervalSinceReferenceDate(ti float64) NSCalendarDate {
	return NewNSCalendarDateWithTimeIntervalSinceReferenceDate(ti)
}

// See: https://developer.apple.com/documentation/Foundation/NSCalendarDate/initWithYear:month:day:hour:minute:second:timeZone:
func NewNSCalendarDateWithYearMonthDayHourMinuteSecondTimeZone(year int, month uint, day uint, hour uint, minute uint, second uint, aTimeZone INSTimeZone) NSCalendarDate {
	instance := getNSCalendarDateClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithYear:month:day:hour:minute:second:timeZone:"), year, month, day, hour, minute, second, aTimeZone)
	return NSCalendarDateFromID(rv)
}

// Deprecated: Use [NewNSCalendarDateWithYearMonthDayHourMinuteSecondTimeZone] instead.
//
//go:fix inline
func NewCalendarDateWithYearMonthDayHourMinuteSecondTimeZone(year int, month uint, day uint, hour uint, minute uint, second uint, aTimeZone INSTimeZone) NSCalendarDate {
	return NewNSCalendarDateWithYearMonthDayHourMinuteSecondTimeZone(year, month, day, hour, minute, second, aTimeZone)
}
