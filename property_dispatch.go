// SPDX-License-Identifier: CC0-1.0
// Public-domain example code (CC0) - see LICENSE.

// -----------------------------------------------------------------------------
// 3. Property Get callbacks: answer a client's ReadProperty
//    https://bacnetstack.com/documentation/using-the-stack/serving-property-values/
//
// The stack calls these when a client reads a property, one callback per data
// type (main.go registers them). Each returns (value, true) for an (object,
// property) pair it serves, and (zero, false) for anything else;
// cgobridge/callbacks.go writes the value into the stack's buffer.
//
// A false return is not always an error on the wire. The stack answers an error
// only for the few properties it will not invent (Present_Value,
// Number_Of_States, Relinquish_Default, Local_Date, Local_Time). For any other
// property it substitutes a default: Object_Name "Object <type>,<instance>",
// Units no-units, otherwise a zero value. Required Device properties such as
// Max_APDU_Length_Accepted are answered that way, so do not end a callback with
// an error. The last argument, errorCode, is read only when you return false:
// set it only where this device knows the read is wrong (here, only State_Text
// with an index past the end).
//
// Adding an object? Most callbacks match on type AND instance, so a new instance
// falls through them silently. TUTORIAL.md "Add a second analog input" lists
// every edit, and why the result must be read back and compared.
//
// Device state lives in common.DeviceState, reached through common.WithState()
// (see common/device_state.go).
// -----------------------------------------------------------------------------

package main

import "github.com/chipkin/bacnet-profile-example-b-ss-go/common"

// getPropertyReal answers REAL (floating point) - the Analog Input's
// Present_Value.
func getPropertyReal(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) (float32, bool) {
	var result float32
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance == s.DeviceInstance &&
			objectType == common.ObjectTypeAnalogInput &&
			objectInstance == analogInputInstance &&
			propertyIdentifier == common.PropertyIdentifierPresentValue {
			// ON REAL HARDWARE: return the live sensor reading here, read
			// from a cached variable your hardware updates (as
			// s.AnalogInput1Value is), NOT directly from a slow/blocking
			// device (I2C, SPI, ADC conversion): this callback runs on the
			// BACnetStack_Tick() call, so blocking it delays all BACnet
			// processing. Sample the sensor on a timer/another goroutine
			// and just hand back the latest value from here.
			result = s.AnalogInput1Value
			ok = true
		}
	})
	return result, ok
}

// getPropertyEnumerated answers ENUMERATED - the Binary Input's
// Present_Value (0 = inactive, 1 = active) and Polarity, the Analog Input's
// Units and Reliability, and the Network Port's BACnet_IP_Mode.
func getPropertyEnumerated(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) (uint32, bool) {
	var result uint32
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance != s.DeviceInstance {
			return
		}
		if objectType == common.ObjectTypeBinaryInput && objectInstance == binaryInputInstance {
			if propertyIdentifier == common.PropertyIdentifierPresentValue {
				// ON REAL HARDWARE: return your cached input state here -
				// the same rule as getPropertyReal above applies.
				result, ok = s.BinaryInput1Value, true
				return
			}
			if propertyIdentifier == common.PropertyIdentifierPolarity {
				result, ok = common.PolarityNormal, true // required property of a Binary Input
				return
			}
		}
		if objectType == common.ObjectTypeAnalogInput && objectInstance == analogInputInstance {
			if propertyIdentifier == common.PropertyIdentifierUnits {
				result, ok = common.EngineeringUnitsDegreesCelsius, true
				return
			}
			// Reliability (enabled in main.go). The stack also reads it
			// through this callback to build Status_Flags, so once enabled it
			// must always answer: if it declines, the stack silently
			// substitutes 0 (no-fault-detected), and the sensor reports
			// itself healthy forever.
			if propertyIdentifier == common.PropertyIdentifierReliability {
				result, ok = s.AnalogInput1Reliability, true
				return
			}
		}
		if objectType == common.ObjectTypeNetworkPort &&
			objectInstance == networkPortInstance &&
			propertyIdentifier == common.PropertyIdentifierBacnetIPMode {
			result, ok = common.BacnetIPModeNormal, true // not foreign-device, not BBMD
			return
		}
	})
	return result, ok
}

// getPropertyUnsignedInteger answers UNSIGNED INTEGER - the Multi-State
// Input's Present_Value and Number_Of_States (and its State_Text array
// length), the Device's Vendor_Identifier (the stack also uses
// Vendor_Identifier to build I-Am), and the Network Port's Reference_Port and
// BACnet_IP_UDP_Port. (The stack answers a BACnet/IP port's APDU_Length
// itself, so it is not served here.)
func getPropertyUnsignedInteger(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) (uint32, bool) {
	var result uint32
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance != s.DeviceInstance {
			return
		}
		if objectType == common.ObjectTypeMultiStateInput && objectInstance == multiStateInputInstance {
			if propertyIdentifier == common.PropertyIdentifierPresentValue {
				result, ok = s.MultiStateInput1Value, true // valid range is 1..Number_Of_States
				return
			}
			if propertyIdentifier == common.PropertyIdentifierNumberOfStates {
				result, ok = multiStateInputNumberOfStates, true // required property
				return
			}
			// State_Text is an array. The stack asks for its LENGTH here
			// (array index 0) before reading each element via
			// getPropertyCharString.
			if propertyIdentifier == common.PropertyIdentifierStateText && useArrayIndex && propertyArrayIndex == 0 {
				result, ok = multiStateInputNumberOfStates, true
				return
			}
		}
		if objectType == common.ObjectTypeDevice &&
			objectInstance == s.DeviceInstance &&
			propertyIdentifier == common.PropertyIdentifierVendorIdentifier {
			result, ok = vendorIdentifier, true
			return
		}
		if objectType == common.ObjectTypeNetworkPort && objectInstance == networkPortInstance {
			if propertyIdentifier == common.PropertyIdentifierReferencePort {
				result, ok = common.NetworkPortReferencePortNone, true
				return
			}
			if propertyIdentifier == common.PropertyIdentifierBacnetIPUDPPort {
				result, ok = uint32(s.BacnetIPUDPPort), true
				return
			}
		}
	})
	return result, ok
}

// getPropertyBool answers BOOLEAN - Out_Of_Service is a required property
// of every input object and of the Network Port. This is a read-only
// sensor, so nothing is ever out of service: always false.
func getPropertyBool(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) (bool, bool) {
	var result bool
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance != s.DeviceInstance {
			return
		}
		if propertyIdentifier == common.PropertyIdentifierOutOfService &&
			(objectType == common.ObjectTypeAnalogInput ||
				objectType == common.ObjectTypeBinaryInput ||
				objectType == common.ObjectTypeMultiStateInput ||
				objectType == common.ObjectTypeNetworkPort) {
			result, ok = false, true
		}
	})
	return result, ok
}

// getPropertyOctetString answers OCTET STRING - the Network Port's
// BACnet/IP addressing. The stack cannot know the host's IP, so the
// application must supply IP_Address and IP_Subnet_Mask (and
// IP_Default_Gateway). Each is four octets. The stack also reads IP_Address
// (with BACnet_IP_UDP_Port) to build the port's six-octet MAC_Address - so if
// this callback declines, all four read back as empty octet strings, with no
// error.
func getPropertyOctetString(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) ([]byte, bool) {
	var result []byte
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance != s.DeviceInstance ||
			objectType != common.ObjectTypeNetworkPort ||
			objectInstance != networkPortInstance {
			return
		}
		switch propertyIdentifier {
		case common.PropertyIdentifierIPAddress:
			result, ok = append([]byte(nil), s.IPAddress[:]...), true
		case common.PropertyIdentifierIPSubnetMask:
			result, ok = append([]byte(nil), s.IPSubnetMask[:]...), true
		case common.PropertyIdentifierIPDefaultGateway:
			result, ok = append([]byte(nil), s.IPDefaultGateway[:]...), true
		}
	})
	return result, ok
}

// getPropertyCharString answers CHARACTER STRING - Object_Name for each
// object, the Multi-State Input's State_Text array, and the Device's
// remaining identity strings (Description, Vendor_Name, Model_Name,
// Firmware_Revision, Application_Software_Version).
func getPropertyCharString(deviceInstance uint32, objectType uint16, objectInstance uint32, propertyIdentifier uint32, useArrayIndex bool, propertyArrayIndex uint32, errorCode *uint32) (string, bool) {
	var result string
	var ok bool
	common.WithState(func(s *common.DeviceState) {
		if deviceInstance != s.DeviceInstance {
			return
		}

		// State_Text (optional) - one label per state of the Multi-State
		// Input. It is a BACnet array, so the stack asks for one element at
		// a time by index (1..Number_Of_States). Present_Value 1 -> "On",
		// 2 -> "Off", 3 -> "Auto".
		if objectType == common.ObjectTypeMultiStateInput &&
			objectInstance == multiStateInputInstance &&
			propertyIdentifier == common.PropertyIdentifierStateText &&
			useArrayIndex {
			if propertyArrayIndex >= 1 && propertyArrayIndex <= multiStateInputNumberOfStates {
				result, ok = multiStateInputStateText[propertyArrayIndex-1], true
				return
			}
			// The one place in this file where naming an error is right: the
			// client asked for State_Text[n] and this object has no element n.
			// (The stack checks n against the length served for index 0 first;
			// this line still answers correctly if that length and this table
			// ever disagree.)
			if errorCode != nil {
				*errorCode = common.ErrorCodeInvalidArrayIndex
			}
			return
		}

		// Object_Name - the colour name for each object.
		if propertyIdentifier == common.PropertyIdentifierObjectName {
			switch {
			case objectType == common.ObjectTypeDevice && objectInstance == s.DeviceInstance:
				// The configured name (--deviceName), not the constant: it
				// must be unique per unit. Who-Has by name resolves through
				// this callback too.
				result, ok = s.DeviceName, true
			case objectType == common.ObjectTypeAnalogInput && objectInstance == analogInputInstance:
				result, ok = "Bronze", true
			case objectType == common.ObjectTypeBinaryInput && objectInstance == binaryInputInstance:
				result, ok = "Emerald", true
			case objectType == common.ObjectTypeMultiStateInput && objectInstance == multiStateInputInstance:
				result, ok = "Hot Pink", true
			case objectType == common.ObjectTypeNetworkPort && objectInstance == networkPortInstance:
				result, ok = "Vermilion", true
			}
			if ok {
				return
			}
		}

		// The remaining strings are all on the Device object - its
		// identity, read by clients and used to populate the device's
		// I-Am / object list.
		if objectType == common.ObjectTypeDevice && objectInstance == s.DeviceInstance {
			switch propertyIdentifier {
			case common.PropertyIdentifierDescription:
				result, ok = deviceDescription, true
			case common.PropertyIdentifierVendorName:
				result, ok = vendorName, true
			case common.PropertyIdentifierModelName:
				result, ok = modelName, true
			case common.PropertyIdentifierFirmwareRevision:
				result, ok = firmwareRevision, true
			case common.PropertyIdentifierApplicationSoftwareVersion:
				result, ok = appVersion, true
			}
		}
	})
	return result, ok
}
