// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { SharedTestingModule } from '../../shared.module';
import { CopyInputComponent } from './copy-input.component';

describe('CopyInputComponent', () => {
    let fixture: ComponentFixture<CopyInputComponent>;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [SharedTestingModule],
        }).compileComponents();
        fixture = TestBed.createComponent(CopyInputComponent);
    });

    const show = (inputs: Partial<CopyInputComponent>) => {
        Object.assign(fixture.componentInstance, inputs);
        fixture.detectChanges();
        return fixture.nativeElement.querySelectorAll(
            'input, textarea, clr-icon, button, .command-title'
        ).length;
    };

    ['', null, undefined].forEach(defaultValue =>
        [{}, { iconMode: true }, { linkMode: true }].forEach(mode =>
            it(`should show nothing for ${JSON.stringify({
                defaultValue,
                ...mode,
            })}`, () => {
                expect(show({ defaultValue, ...mode })).toBe(0);
            })
        )
    );

    it('should show the box and the copy icon once there is a value', () => {
        show({ defaultValue: '' });
        show({ defaultValue: 'docker pull hello-world' });
        const element: HTMLElement = fixture.nativeElement;
        expect(element.querySelector('input.command-input')).toBeTruthy();
        expect(element.querySelector('clr-icon')).toBeTruthy();
    });
});
