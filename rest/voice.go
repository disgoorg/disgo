package rest

import (
	"github.com/disgoorg/disgo/discord"
)

var _ Voice = (*voiceImpl)(nil)

// NewVoice returns a new [Voice] which uses the given [Client] to make requests.
func NewVoice(client Client) Voice {
	return &voiceImpl{client: client}
}

// Voice provides access to Discord's voice endpoints.
//
// See: https://discord.com/developers/docs/resources/voice
type Voice interface {
	// GetVoiceRegions returns an array of [discord.VoiceRegion] objects that can be used when setting a voice or stage channel's rtc_region.
	//
	// See: https://discord.com/developers/docs/resources/voice#list-voice-regions
	GetVoiceRegions(opts ...RequestOpt) ([]discord.VoiceRegion, error)
}

type voiceImpl struct {
	client Client
}

func (s *voiceImpl) GetVoiceRegions(opts ...RequestOpt) (regions []discord.VoiceRegion, err error) {
	err = s.client.Do(GetVoiceRegions.Compile(nil), nil, &regions, opts...)
	return
}
