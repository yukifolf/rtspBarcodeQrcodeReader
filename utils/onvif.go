package utils

import (
	"fmt"
	"log"

	"github.com/use-go/onvif"
)

type Onvif struct {
	Ip       string
	Port     int
	Username string
	Password string
}

func (o *Onvif) GetDevice(logger *log.Logger) (*onvif.Device, error) {
	logger.Println("Creating ONVIF device...")
	device, err := onvif.NewDevice(onvif.DeviceParams{
		Xaddr:    fmt.Sprintf("http://%s:%d/onvif/device_service", o.Ip, o.Port),
		Username: o.Username,
		Password: o.Password,
	})
	if err != nil {
		logger.Printf("Failed to create ONVIF device: %v", err)
		return nil, fmt.Errorf("failed to create ONVIF device: %w", err)
	}
	logger.Println("ONVIF device created successfully.")
	return device, nil
}

// SubscribeEvent sends the subscription request to the camera
func (o *Onvif) SubscribeEvent(logger *log.Logger, notificationEndpoint string) error {
	logger.Println("Subscribing camera to event notifications...")

	device, err := o.GetDevice(logger)
	if err != nil {
		return fmt.Errorf("failed to get ONVIF device: %w", err)
	}

	subscribeRequest := fmt.Sprintf(`\n
<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope" xmlns:wsnt="http://docs.oasis-open.org/wsn/b-2">
	<s:Body>
		<wsnt:Subscribe>
			<wsnt:ConsumerReference>
				<Address>%s/notifications</Address>
			</wsnt:ConsumerReference>
			<wsnt:InitialTerminationTime>PT1H</wsnt:InitialTerminationTime>
		</wsnt:Subscribe>
	</s:Body>
</s:Envelope>`, notificationEndpoint)

	response, err := device.CallMethod(subscribeRequest)
	if err != nil {
		logger.Printf("Failed to send Subscribe request: %v", err)
		return fmt.Errorf("failed to subscribe to events: %w", err)
	}

	logger.Printf("Subscription response: %s", response)
	logger.Println("Subscription successful.")
	return nil
}
